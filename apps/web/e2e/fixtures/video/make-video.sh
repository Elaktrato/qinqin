#!/bin/sh
# Makes the video page's e2e fixture (#470): ep.webm, eight seconds of one calm colour with a 440 Hz tone, VP8 and
# Opus in WebM (codecs every Chromium plays, no patent questions), 160 x 90 at 10 frames a second, about 40 kB.
# Nothing in it is anyone else's work: ffmpeg's own test sources (lavfi `color` and `sine`) draw and sound it.
# Bit-exact flags keep the output the same from run to run of one ffmpeg build.
#
#   apps/web/e2e/fixtures/video/make-video.sh [out dir]    (default: this folder; needs ffmpeg with libvpx and libopus)
set -eu
out=${1:-$(dirname "$0")}
ffmpeg -nostdin -hide_banner -loglevel error -y \
	-f lavfi -i 'color=c=0x3a6ea5:s=160x90:r=10:d=8' \
	-f lavfi -i 'sine=frequency=440:sample_rate=48000:duration=8' \
	-map 0:v -map 1:a -c:v libvpx -b:v 40k -g 10 -c:a libopus -b:a 24k -shortest \
	-fflags +bitexact -flags:v +bitexact -flags:a +bitexact -map_metadata -1 \
	"$out/ep.webm"
