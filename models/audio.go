package models

type AudioFile struct {
	BaseFile
}

func (v AudioFile) Path() string {
	return v.FilePath
}

func (v AudioFile) OutputName() string {
	return v.BaseFile.OutputName()
}
