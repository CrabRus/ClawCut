package cmd

import (
	"clawcut/models"
	"clawcut/services"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var (
	flagAudio bool
	flagVideo bool
	flagDir   string
)

var splitCmd = &cobra.Command{
	Use:   "split [file]",
	Short: "Split video into audio and/or silent video",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {

		filePath := args[0]

		// Перевірка існування файлу
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			log.Fatalf("File not found: %s", filePath)
		}

		// Перевірка підтримуваного формату
		supported := []string{"mp4", "mov", "avi", "mkv"}
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(filePath)), ".")

		isSupported := false
		for _, f := range supported {
			if f == ext {
				isSupported = true
				break
			}
		}
		if !isSupported {
			log.Fatalf("Format '%s' is not supported", ext)
		}

		// Створення Splitter і медіа-об'єкта
		splitter := services.NewSplitter()
		media := models.VideoFile{
			BaseFile: models.BaseFile{
				FilePath: filePath,
			},
		}

		// Якщо прапорці не вказані — робити обидві операції
		if !flagAudio && !flagVideo {
			flagAudio = true
			flagVideo = true
		}
		// Визначення вихідної директорії
		resolvedDir, err := services.ResolveOutputDir(filePath, flagDir)
		if err != nil {
			log.Fatal(err)
		}
		flagDir = resolvedDir
		// Пошук ffmpeg
		fmt.Println("Searching for ffmpeg.exe...")
		ffmpegPath, err := splitter.FindFFmpeg()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Found:", ffmpegPath)
		// Формування результату
		result := models.CommandResult{
			InputFile: filePath,
		}

		// Виконання потрібних операцій: аудіо / відео / обидва
		switch {
		case flagAudio && flagVideo:
			fmt.Println("Extracting audio...")
			audioOut, err := splitter.ExtractAudio(media, flagDir)
			if err != nil {
				log.Fatal(err)
			}
			result.Files = append(result.Files, audioOut)

			fmt.Println("Creating video without audio...")
			videoOut, err := splitter.ExtractVideo(media, flagDir)
			if err != nil {
				log.Fatal(err)
			}
			result.Files = append(result.Files, videoOut)

		case flagAudio:
			fmt.Println("Extracting audio...")
			audioOut, err := splitter.ExtractAudio(media, flagDir)
			if err != nil {
				log.Fatal(err)
			}
			result.Files = append(result.Files, audioOut)

		case flagVideo:
			fmt.Println("Creating video without audio...")
			videoOut, err := splitter.ExtractVideo(media, flagDir)
			if err != nil {
				log.Fatal(err)
			}
			result.Files = append(result.Files, videoOut)
		}

		// Шлях до result.json (біля .exe)
		exeDir, _ := filepath.Abs(filepath.Dir(os.Args[0]))
		jsonPath := filepath.Join(exeDir, "result.json")
		// Додавання результату у JSON
		if err := services.AppendResult(result, jsonPath); err != nil {
			log.Fatal(err)
		}

		fmt.Println("JSON appended to:", jsonPath)

		fmt.Println("Done!")
	},
}

func init() {
	splitCmd.Flags().BoolVarP(&flagAudio, "audio", "a", false, "Extract audio only")
	splitCmd.Flags().BoolVarP(&flagVideo, "video", "v", false, "Create video without audio")
	splitCmd.Flags().StringVarP(&flagDir, "dir", "d", "", "Output directory")
	rootCmd.AddCommand(splitCmd)
}

func SplitCommand() *cobra.Command {
	return splitCmd
}
