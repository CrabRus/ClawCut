package models

import "path/filepath"

type BaseFile struct {
	FilePath string
}

func (f BaseFile) OutputName() string {
	base := filepath.Base(f.FilePath)
	name := base[:len(base)-len(filepath.Ext(base))]
	return name
}

type MediaFile interface {
	Path() string
	OutputName() string
}
