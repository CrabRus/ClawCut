package models

type VideoFile struct {
	BaseFile
}

func (v VideoFile) Path() string {
	return v.FilePath
}

func (v VideoFile) OutputName() string {
	return v.BaseFile.OutputName()
}
