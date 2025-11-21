package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "clawcut",
	Short: "Split video files into extracted audio and a silent video track.",
	Long: `ClawCut is a simple command-line tool for splitting video files into separate components.
It can extract the audio track into an MP3 file and create a silent version of the original video.
Useful for editors, content creators, and automation pipelines where isolated audio or silent video is required.
`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
