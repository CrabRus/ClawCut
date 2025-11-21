package services

import (
	"clawcut/models"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Splitter struct{}

// Створює новий Splitter
func NewSplitter() *Splitter {
	return &Splitter{}
}

// Пошук ffmpeg у тій же директорії, що й виконуваний файл, або в PATH
func (s *Splitter) FindFFmpeg() (string, error) {
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)

		// ffmpeg.exe біля .exe
		ffmpegPath := filepath.Join(exeDir, "ffmpeg.exe")
		if _, err := os.Stat(ffmpegPath); err == nil {
			return ffmpegPath, nil
		}

		// ffmpeg без розширення
		ffmpegPathNoExt := filepath.Join(exeDir, "ffmpeg")
		if _, err := os.Stat(ffmpegPathNoExt); err == nil {
			return ffmpegPathNoExt, nil
		}
	}

	// Системний PATH
	if path, err := exec.LookPath("ffmpeg"); err == nil {
		return path, nil
	}

	return "", errors.New("ffmpeg not found next to the executable or in PATH")
}

// Створення директорії, якщо вона відсутня
func ensureDir(dir string) error {
	return os.MkdirAll(dir, os.ModePerm)
}

// Визначення вихідної папки або створення output_<filename>
func ResolveOutputDir(inputFile string, customDir string) (string, error) {
	// Користувач вказав директорію
	if customDir != "" {
		if err := ensureDir(customDir); err != nil {
			return "", err
		}
		return customDir, nil
	}

	// Папка поруч з .exe
	exePath, err := os.Executable()
	if err != nil {
		exePath = "."
	}
	exeDir := filepath.Dir(exePath)

	base := filepath.Base(inputFile)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	finalDir := filepath.Join(exeDir, "output_"+name)

	if err := ensureDir(finalDir); err != nil {
		return "", err
	}
	return finalDir, nil
}

// Витяг аудіо у mp3
func (s *Splitter) ExtractAudio(media models.MediaFile, outDir string) (string, error) {
	if err := ensureDir(outDir); err != nil {
		return "", err
	}

	output := filepath.Join(outDir, media.OutputName()+".mp3")

	ffmpegPath, err := s.FindFFmpeg()
	if err != nil {
		return "", err
	}

	cmd := exec.Command(ffmpegPath,
		"-y",
		"-i", media.Path(),
		"-vn",
		"-acodec", "mp3",
		output,
	)

	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	if err := cmd.Run(); err != nil {
		return "", err
	}
	return output, nil
}

// Створення відео без звуку
func (s *Splitter) ExtractVideo(media models.MediaFile, outDir string) (string, error) {
	if err := ensureDir(outDir); err != nil {
		return "", err
	}

	output := filepath.Join(outDir, media.OutputName()+"_noaudio.mp4")

	ffmpegPath, err := s.FindFFmpeg()
	if err != nil {
		return "", err
	}

	cmd := exec.Command(ffmpegPath,
		"-y",
		"-i", media.Path(),
		"-an",
		"-vcodec", "copy",
		output,
	)

	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	if err := cmd.Run(); err != nil {
		return "", err
	}
	return output, nil
}

// Запуск поділу та запис результату в result.json
func (s *Splitter) SplitAndSave(media models.MediaFile, customOutDir string) (models.CommandResult, error) {
	outDir, err := ResolveOutputDir(media.Path(), customOutDir)
	if err != nil {
		return models.CommandResult{}, err
	}

	var created []string

	// Аудіо
	if audioPath, err := s.ExtractAudio(media, outDir); err == nil {
		created = append(created, audioPath)
	}

	// Відео без аудіо
	if videoPath, err := s.ExtractVideo(media, outDir); err == nil {
		created = append(created, videoPath)
	}

	result := models.CommandResult{
		InputFile: media.Path(),
		Files:     created,
	}

	// Запис у result.json
	jsonPath := filepath.Join(outDir, "result.json")
	if err := AppendResult(result, jsonPath); err != nil {
		_ = result.Save(jsonPath)
		return result, err
	}

	return result, nil
}

// Додавання нового запису у result.json, без перезапису старих
func AppendResult(result models.CommandResult, jsonPath string) error {
	var all []models.CommandResult

	// Файл існує → читаємо
	if _, err := os.Stat(jsonPath); err == nil {
		data, err := os.ReadFile(jsonPath)
		if err != nil {
			return err
		}

		if len(data) > 0 {
			// Спроба прочитати масив
			if err := json.Unmarshal(data, &all); err != nil {

				// Спроба прочитати один об’єкт
				var single models.CommandResult
				if err2 := json.Unmarshal(data, &single); err2 == nil {
					all = append(all, single)
				} else {
					// Некоректний JSON → починаємо заново
					all = []models.CommandResult{}
				}
			}
		}
	}

	// Додаємо новий результат
	all = append(all, result)

	// Записуємо назад
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(jsonPath, data, 0644)
}
