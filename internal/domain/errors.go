package domain

import "errors"

// config errors
var ErrServerAddressEmpty error = errors.New("server address is empty")
var ErrServerRequestReadingTimeoutEmpty error = errors.New("server request reading timeout is empty")
var ErrServerRequestReadingTimeoutInvalid error = errors.New("server request reading timeout is invalid")
