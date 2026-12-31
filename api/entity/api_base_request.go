package entity

// Request は ValidateAndParse で検証と正規化 (trim など) をする入力
type Request interface {
	ValidateAndParse() error
}
