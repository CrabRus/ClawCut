# ClawCut

ClawCut is a simple command-line tool to split video files into audio and video components using `ffmpeg`. It allows you to extract audio as MP3 or create a video without audio while keeping output organized.

## Features

- **Extract audio** from video files (`mp4`, `mov`, `avi`, `mkv`) to MP3  
- **Create video files without audio**  
- **Suppresses ffmpeg console output** for a clean CLI experience  
- **Organized output**: folders next to the executable or a custom directory  
- **Appends results to `result.json`** instead of overwriting, keeping a full history  

## Requirements

- **Windows** (tested)  
- `ffmpeg.exe` must be placed **next to the ClawCut executable**

## Installation

1. Download or build the `clawcut.exe` executable  
2. Place `ffmpeg.exe` in the same folder as `clawcut.exe`  
3. Open a terminal (PowerShell or CMD) in the folder containing the executable

## Usage

Basic command structure:

```console
clawcut split [file_path] [flags]
```

### Flags

* `-a`, `--audio` – Extract only audio  
* `-v`, `--video` – Extract only video without audio  
* `-d [directory]`, `--dir [directory]` – Specify a custom output folder

### **Examples**

**Extract audio only:**

```console
clawcut split "C:\Videos\example.mp4" -a
```

**Extract video without audio:**
```console
clawcut split "C:\Videos\example.mp4" -v
```

**Extract both audio and video:**


```console
clawcut split "C:\Videos\example.mp4"
```

**Specify a custom output directory:**

```console
clawcut split "C:\Videos\example.mp4" -a -d "C:\Output"
```

## Output

* By default, output is stored in a folder next to the executable named `output_<filename>`.
* Audio files: `<original_name>.mp3`
* Video files without audio: `<original_name>_noaudio.mp4`
* `result.json` contains a log of all processed files. New results are **appended automatically**.

## How It Works

1. The program locates `ffmpeg.exe` next to `clawcut.exe`.
2. It verifies the input file exists and has a supported format (`mp4`, `mov`, `avi`, `mkv`).
3. Depending on the flags:
    * Audio is extracted using ffmpeg to MP3.
    * Video is copied without audio to a new MP4 file.
4. Output is saved in a structured folder.
5. Each processed file is logged in `result.json` with input and output paths.

## License

This project is open-source and free to use.

