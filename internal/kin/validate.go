package kin

import "fmt"

// 归一化角区间校验。T=θ/β 只在 [0,1] 上有定义，越界输入属于
// 调用方（API 或 CLI）应拒绝的非法参数，这里提供统一的判断。

// ValidT 报告归一化角 t 是否落在升程区间 [0,1] 内。
func ValidT(t float64) bool {
	return t >= 0 && t <= 1
}

// ErrT 说明 t 越界。文案给出允许的区间，用户可据此修正输入。
type ErrT struct {
	T     float64
	Lower float64
	Upper float64
}

// Error 实现 error 接口。
func (e ErrT) Error() string {
	return fmt.Sprintf(
		"normalized angle %g outside [%g, %g]",
		e.T, e.Lower, e.Upper,
	)
}

// CheckT 校验单个归一化角，越界返回 ErrT。
func CheckT(t float64) error {
	if !ValidT(t) {
		return ErrT{T: t, Lower: 0, Upper: 1}
	}
	return nil
}

// CheckTs 校验一组归一化角，返回第一个越界角的位置与错误。
// 索引 i 等于 len 表示全部合法。
func CheckTs(ts []float64) (int, error) {
	for i, t := range ts {
		if err := CheckT(t); err != nil {
			return i, err
		}
	}
	return len(ts), nil
}

// CheckProfile 校验规律名，未知规律返回 ErrUnknownProfile。
func CheckProfile(p Profile) error {
	if p.Valid() {
		return nil
	}
	return ErrUnknownProfile(p)
}

// Verify 同时校验规律与一组归一化角；两者都合法才返回 nil。
func Verify(p Profile, ts []float64) error {
	if err := CheckProfile(p); err != nil {
		return err
	}
	_, err := CheckTs(ts)
	return err
}
