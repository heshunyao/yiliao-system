package constants

// ErrorCode 业务错误码
// 约定：0 表示成功，其余按服务分段，便于前端与日志统一识别
//	10000-19999 通用
//	20000-29999 用户
//	30000-39999 科室
//	40000-49999 医生/排班
//	50000-59999 就诊
//	60000-69999 处方/药品
//	70000-79999 订单
//	80000-89999 支付
type ErrorCode int

const (
	// Success 成功
	Success ErrorCode = 0

	// 通用错误
	SystemError      ErrorCode = 10001
	ParamInvalid     ErrorCode = 10002
	DBError          ErrorCode = 10003
	CacheError       ErrorCode = 10004
	Unauthorized     ErrorCode = 10005
	Forbidden        ErrorCode = 10006
	ResourceNotFound ErrorCode = 10007
	TooManyRequests  ErrorCode = 10008

	// 用户服务
	UserNotFound  ErrorCode = 20001
	PasswordError ErrorCode = 20002
	UserExists    ErrorCode = 20003
	UserDisabled  ErrorCode = 20004

	// 科室服务
	DepartmentNotFound   ErrorCode = 30001
	DepartmentExists     ErrorCode = 30002
	DepartmentHasDoctors ErrorCode = 30003

	// 医生/排班
	DoctorNotFound   ErrorCode = 40001
	ScheduleNotFound ErrorCode = 40002
	ScheduleConflict ErrorCode = 40003

	// 就诊
	VisitNotFound      ErrorCode = 50001
	VisitStatusInvalid ErrorCode = 50002

	// 处方/药品
	DrugNotFound         ErrorCode = 60001
	DrugDisabled         ErrorCode = 60002
	StockInsufficient    ErrorCode = 60003
	PrescriptionNotFound ErrorCode = 60004

	// 订单
	OrderNotFound      ErrorCode = 70001
	OrderStatusInvalid ErrorCode = 70002

	// 支付
	PaymentNotFound ErrorCode = 80001
	PaymentFailed   ErrorCode = 80002
)

// Message 返回错误码对应的默认提示信息
func (e ErrorCode) Message() string {
	switch e {
	case Success:
		return "success"
	case SystemError:
		return "系统内部错误"
	case ParamInvalid:
		return "请求参数无效"
	case DBError:
		return "数据库操作失败"
	case CacheError:
		return "缓存操作失败"
	case Unauthorized:
		return "未授权，请先登录"
	case Forbidden:
		return "权限不足"
	case ResourceNotFound:
		return "资源不存在"
	case TooManyRequests:
		return "请求过于频繁，请稍后再试"
	case UserNotFound:
		return "用户不存在"
	case PasswordError:
		return "用户名或密码错误"
	case UserExists:
		return "用户已存在"
	case UserDisabled:
		return "账号已被禁用"
	case DepartmentNotFound:
		return "科室不存在"
	case DepartmentExists:
		return "科室已存在"
	case DepartmentHasDoctors:
		return "科室下仍有医生，无法删除"
	case DoctorNotFound:
		return "医生不存在"
	case ScheduleNotFound:
		return "排班不存在"
	case ScheduleConflict:
		return "该时段排班已存在"
	case VisitNotFound:
		return "就诊记录不存在"
	case VisitStatusInvalid:
		return "就诊状态不允许该操作"
	case DrugNotFound:
		return "药品不存在"
	case DrugDisabled:
		return "药品已停用"
	case StockInsufficient:
		return "药品库存不足"
	case PrescriptionNotFound:
		return "处方不存在"
	case OrderNotFound:
		return "订单不存在"
	case OrderStatusInvalid:
		return "订单状态不允许该操作"
	case PaymentNotFound:
		return "支付记录不存在"
	case PaymentFailed:
		return "支付失败"
	default:
		return "未知错误"
	}
}
