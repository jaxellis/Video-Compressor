This directory is for bundling platform FFmpeg/FFprobe binaries into the Go
binary via the `embed` package.

Folder layout (suggested):

- ffmpeg/windows/ffmpeg.exe
- ffmpeg/windows/ffprobe.exe
- ffmpeg/linux/ffmpeg
- ffmpeg/linux/ffprobe

Place the platform-specific binaries (small static builds) under the folders
above before building the Go binary. The program will extract and use the
embedded binaries unless an argument is used to use the installed instance of ffmpeg.

See `scripts/download_ffmpeg.ps1` for a helper to download common builds.
See `scripts/write_ffmpeg_version.ps1` to create version files for the to-be embedded ffmpeg.
