# Video Compressor

A small CLI tool in Go to compress videos to a target size (in MB) using FFmpeg. It defaults to using x265 (HEVC) for video encoding. You can optionally choose x264 (AVC).

## Features

- Input file (required)
- Output file (optional)
- Target size in MB (required)
- Defaults to x265, optional x264 via flag
- Basic logging and error checking

## Requirements

- Go 1.25+
- FFmpeg (ffmpeg and ffprobe)

## Building

From the repository root (PowerShell):

```pwsh
pwsh -NoProfile -ExecutionPolicy Bypass -File .\scripts\download_ffmpeg.ps1 -Platforms 'windows'
```

```pwsh
pwsh -NoProfile -ExecutionPolicy Bypass -File .\scripts\write_ffmpeg_version.ps1
```

```pwsh
go build
```

## Usage

Place somewhere and add the file to your path.
Then you can call the program from wherever you need it.

```pwsh
# Basic usage: specify input and -size in MB
video-compressor -size 50 input.mp4

# Specify output filename
video-compressor -o out.mp4 -size 50 input.mp4

# Use x264 instead of x265
video-compressor -codec x264 -size 50 input.mp4
```

## How it works

- The program uses `ffprobe` to get the input duration, estimates the video bitrate required to reach the target file size, and runs `ffmpeg` with those bitrates.
- It uses `x265` by default, unless `-codec x264` is set.

## Limitations and notes

- This approach approximates target size via bitrate and may not be exact due to container overhead and encoder behavior.
- Very small target sizes may be impossible (program will error if the allocation would be negative).
- The repo will download the FFmpeg binaries and embed them into the executable file.

## License

MIT
