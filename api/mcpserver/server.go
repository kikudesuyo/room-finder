// Package mcpserver は AI クライアント向けのリモート MCP。検索条件と募集の記録だけを扱う
package mcpserver

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/service"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

type listSearchesInput struct{}

type listSearchesOutput struct {
	Searches []entity.Search `json:"searches"`
}

type createSearchInput struct {
	Name       string `json:"name,omitempty" jsonschema:"画面の切り替えに出す短い名前 (40 文字まで)"`
	Prompt     string `json:"prompt" jsonschema:"利用者が伝えた検索条件をそのまま書いた文章。あとから変更できない"`
	ReplacesID int64  `json:"replaces_id,omitempty" jsonschema:"条件を変えるときは、置き換える古い検索条件の id。古い条件は非表示になる"`
}

type listOffersInput struct {
	SearchID int64 `json:"search_id" jsonschema:"list_searches が返す id"`
}

type listOffersOutput struct {
	Offers []entity.Offer `json:"offers"`
}

type recordOffersInput struct {
	SearchID int64               `json:"search_id" jsonschema:"list_searches が返す id"`
	Offers   []entity.OfferInput `json:"offers" jsonschema:"記録する募集。1回50件まで"`
}

type markEndedInput struct {
	OfferIDs []int64 `json:"offer_ids" jsonschema:"list_offers が返す id。掲載ページで終了を確認したものだけ"`
}

// toolError は利用者に見せてよい文言だけを返し、原因はログに残す
func toolError(err error) error {
	if xerror.GetHTTPErrorCode(err) >= http.StatusInternalServerError {
		slog.Error("mcp tool failed", "cause", xerror.Cause(err))
	}
	return errors.New(xerror.GetStringCode(err) + ": " + xerror.GetErrorMessage(err))
}

func newServer() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "room-finder", Version: "1.0.0"}, nil)

	// subscriptions/listen は接続を開いたままにする要求。このサーバーは通知を送らないので、
	// 断らないと Cloud Run の上限まで残る
	s.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method == "subscriptions/listen" {
				return nil, &jsonrpc.Error{Code: jsonrpc.CodeMethodNotFound, Message: "not supported"}
			}
			return next(ctx, method, req)
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_searches",
		Description: "賃貸の検索条件の一覧。募集を探すときはこの prompt を条件の正とする",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ listSearchesInput) (*mcp.CallToolResult, listSearchesOutput, error) {
		searches, err := service.ListSearches(ctx)
		if err != nil {
			return nil, listSearchesOutput{}, toolError(err)
		}
		return nil, listSearchesOutput{Searches: searches}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_search",
		Description: "検索条件を作る。利用者が頼んだときだけ使う。条件を勝手に緩めて作り直さない",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in createSearchInput) (*mcp.CallToolResult, entity.Search, error) {
		var search *entity.Search
		var err error
		if in.ReplacesID != 0 {
			search, err = service.ReplaceSearch(ctx, in.ReplacesID, in.Name, in.Prompt)
		} else {
			search, err = service.CreateSearch(ctx, in.Name, in.Prompt)
		}
		if err != nil {
			return nil, entity.Search{}, toolError(err)
		}
		return nil, *search, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_offers",
		Description: "検索条件に記録済みの募集。mark が rejected のものは利用者が見送ったので再提案しない。status が ended は掲載終了",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listOffersInput) (*mcp.CallToolResult, listOffersOutput, error) {
		offers, err := service.ListOffers(ctx, in.SearchID)
		if err != nil {
			return nil, listOffersOutput{}, toolError(err)
		}
		return nil, listOffersOutput{Offers: offers}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "record_offers",
		Description: "掲載ページで確認した募集を記録する。検索条件をすべて満たし、条件ごとの根拠 (checks) があるものだけを送る。" +
			"根拠が確認できない条件を推測で matched にしない。同じ URL は更新して掲載中に戻す。受け付けなかった募集は rejected に理由が返る",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in recordOffersInput) (*mcp.CallToolResult, service.RecordResult, error) {
		res, err := service.RecordOffers(ctx, in.SearchID, in.Offers, time.Now())
		if err != nil {
			return nil, service.RecordResult{}, toolError(err)
		}
		return nil, *res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mark_ended",
		Description: "掲載が終了した募集を掲載終了にする",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in markEndedInput) (*mcp.CallToolResult, service.EndResult, error) {
		res, err := service.MarkEnded(ctx, in.OfferIDs, time.Now())
		if err != nil {
			return nil, service.EndResult{}, toolError(err)
		}
		return nil, *res, nil
	})
	return s
}

// NewHandler はセッションを持たない Streamable HTTP のハンドラー (Cloud Run が 0 台になっても動く)
func NewHandler() http.Handler {
	server := newServer()
	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
}
