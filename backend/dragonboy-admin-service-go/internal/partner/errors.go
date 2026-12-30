package partner

import "errors"

// ErrSagaNotAvailable — mirror RpcException FAILED_PRECONDITION
// 'Tài khoản không còn khả dụng' khi lock row trong transaction thấy
// status != ACTIVE. service_impl map sang errs.FailedPrecondition.
var ErrSagaNotAvailable = errors.New("Tài khoản không còn khả dụng")
