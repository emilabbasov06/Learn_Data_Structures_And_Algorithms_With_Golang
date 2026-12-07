package main

import "fmt"

type Video interface {
	Play()
}

type RealVideo struct {
	filename string
}

func NewRealVideo(filename string) *RealVideo {
	fmt.Println("Loading video:", filename)
	return &RealVideo{
		filename: filename,
	}
}

func (v *RealVideo) Play() {
	fmt.Println("Playing:", v.filename)
}

type VideoProxy struct {
	filename string
	video    *RealVideo
}

func (p *VideoProxy) Play() {
	if p.video == nil {
		p.video = NewRealVideo(p.filename)
	}

	p.video.Play()
}

func main() {
	video := &VideoProxy{filename: "video.mp4"}

	fmt.Println("Video player created.")

	video.Play()
	video.Play()
}
