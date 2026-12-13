#!/usr/bin/env bash
# Turns the raw take from record.cjs into the shareable MP4: drops the blank first frames,
# scales 1536x864 to 1920x1080, adds a short fade in and out, H.264 for any player.
set -euo pipefail
cd "$(dirname "$0")/.."
in=raw/progress.webm
out=out/yari-progress-$(date +%F).mp4
mkdir -p out
dur=$(ffprobe -v error -show_entries format=duration -of csv=p=0 "$in")
end=$(awk -v d="$dur" 'BEGIN { printf "%.2f", d - 0.8 }')
ffmpeg -y -v error -ss 0.6 -i "$in" \
  -vf "scale=1920:1080:flags=lanczos,unsharp=5:5:0.4,fade=t=in:st=0:d=0.6,fade=t=out:st=${end}:d=0.6,format=yuv420p" \
  -c:v libx264 -preset slow -crf 20 -r 30 -movflags +faststart -an "$out"
echo "$out"
