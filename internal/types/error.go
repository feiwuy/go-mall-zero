// Package types storage types
package types

type CodeMsg struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// Error 接口
// *CodeMsg 的方法, 让 *CodeMsg 自动满足了 error 接口的要求, 现在 *CodeMsg 可以作为 error 类型的返回值
func (e *CodeMsg) Error() string { return e.Msg }
