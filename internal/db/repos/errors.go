package repos

import "errors"

var ErrNotFound = errors.New("resource not found")

var ErrVideoAlreadyExists = errors.New("lesson already has a video")
