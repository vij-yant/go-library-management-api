package repository

import "errors"

var ErrBookNotFound = errors.New("book not found")

var ErrAuthorNotFound = errors.New("Author not found")
var ErrMappingNotFound = errors.New("Mapping not found")