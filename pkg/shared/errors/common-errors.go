package errors

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/tupi-fintech/yby-go-pkg/errs"
	"github.com/tupi-fintech/yby-go-pkg/id"
	"gorm.io/gorm"
)

var (
	ErrDecodeBody  error = errors.New("error decoding body")
	ErrMissingPath error = errors.New("missing path parameter")
)

func init() {
	errs.RegisterBusinessError(gorm.ErrRecordNotFound, errs.ErrorResponse{
		Code:    http.StatusNotFound,
		Message: "record not found",
	})

	errs.RegisterBusinessError(ErrDecodeBody, errs.ErrorResponse{
		Code:    http.StatusBadRequest,
		Message: "error decoding body",
	})

	errs.RegisterBusinessError(id.ErrInvalidID, errs.ErrorResponse{
		Code:    http.StatusBadRequest,
		Message: id.ErrInvalidID.Error(),
	})
	errs.RegisterBusinessError(ErrMissingPath, errs.ErrorResponse{
		Code:    http.StatusBadRequest,
		Message: ErrMissingPath.Error(),
	})
}

// ErrMissingPathParameter is returned when a required path parameter is missing.
// It is used to indicate that a specific path parameter was expected but not provided in the request.
func ErrMissingPathParameter(param string) error {
	return fmt.Errorf("%w: %v", ErrMissingPath, param)
}
