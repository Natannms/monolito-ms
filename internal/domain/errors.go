package domain

import "errors"

var ErrInvalidProjectName = errors.New("invalid project name")
var ErrInvalidProjectID = errors.New("invalid project id")
var ErrNoFilesProvided = errors.New("no files provided")

type InvalidExtensionError struct {
	Filename string
	Ext      string
}

func (e InvalidExtensionError) Error() string {
	return "invalid file extension: " + e.Ext + " for file " + e.Filename
}