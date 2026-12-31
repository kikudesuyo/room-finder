import { ApiError } from '$lib/api';

export const loginErrorMessage = (error: unknown) => {
	if (error instanceof ApiError) {
		if (error.status === 401) return 'パスワードの不一致';
		if (error.status === 429) return '試行回数の上限、時間をおいて再試行';
		if (error.status === 400) return '入力内容の確認が必要';
	}
	return 'ログインの失敗、時間をおいて再試行';
};
