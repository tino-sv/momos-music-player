package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"github.com/faiface/beep"
	"github.com/faiface/beep/effects"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
	"github.com/faiface/beep/wav"
)

// Audio state management
type AudioPlayer struct {
	songs       []string // File paths
	currentSong int
	streamer    beep.StreamSeekCloser
	ctrl        *beep.Ctrl
	format      beep.Format
	isPlaying   bool
	volume      float64
	nextButton  *widget.Button
	prevButton  *widget.Button
	songInfo    *widget.Label
}

var audioPlayer *AudioPlayer

func init() {
	// Initialize speaker
	speaker.Init(beep.SampleRate(44100), 4096)
	audioPlayer = &AudioPlayer{
		songs:       []string{},
		currentSong: 0,
		isPlaying:   false,
		volume:      0.5, // 50% volume
		nextButton:  widget.NewButton("⏭️ Next", func() {}),
		prevButton:  widget.NewButton("⏮️ Previous", func() {}),
		songInfo:    widget.NewLabel("No song loaded"),
	}
}

func scanDirectory(path string) ([]string, error) {
	var audioFiles []string
	err := filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".mp3" || ext == ".wav" || ext == ".flac" {
				audioFiles = append(audioFiles, path)
			}
		}
		return nil
	})
	return audioFiles, err
}

func loadAudioFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Try to decode as MP3 first, then WAV
	var streamer beep.StreamSeekCloser
	var format beep.Format

	if strings.HasSuffix(strings.ToLower(filename), ".mp3") {
		streamer, format, err = mp3.Decode(file)
		if err != nil {
			return err
		}
	} else if strings.HasSuffix(strings.ToLower(filename), ".wav") {
		streamer, format, err = wav.Decode(file)
		if err != nil {
			return err
		}
	} else {
		return fmt.Errorf("unsupported file format")
	}

	// Close previous streamer if exists
	if audioPlayer.streamer != nil {
		audioPlayer.streamer.Close()
	}

	audioPlayer.streamer = streamer
	audioPlayer.format = format
	audioPlayer.ctrl = &beep.Ctrl{Streamer: beep.Loop(-1, streamer)}

	// Apply volume
	volume := &effects.Volume{
		Streamer: audioPlayer.ctrl,
		Base:     2,
		Volume:   audioPlayer.volume,
		Silent:   false,
	}

	speaker.Play(volume)
	return nil
}

func (ap *AudioPlayer) Play() {
	if len(ap.songs) == 0 {
		fmt.Println("No songs loaded")
		return
	}

	currentFile := ap.songs[ap.currentSong]
	fmt.Printf("Playing: %s\n", filepath.Base(currentFile))

	if err := loadAudioFile(currentFile); err != nil {
		fmt.Printf("Error loading file: %v\n", err)
		return
	}

	ap.isPlaying = true
}

func (ap *AudioPlayer) Pause() {
	if ap.ctrl != nil {
		speaker.Lock()
		ap.ctrl.Paused = !ap.ctrl.Paused
		speaker.Unlock()
		fmt.Println("Toggled pause")
	}
}

func (ap *AudioPlayer) Stop() {
	if ap.streamer != nil {
		speaker.Clear()
		ap.streamer.Close()
		ap.streamer = nil
		ap.ctrl = nil
	}
	ap.isPlaying = false
	fmt.Println("Stopped")
}

func (ap *AudioPlayer) Next() {
	if len(ap.songs) == 0 {
		return
	}

	ap.currentSong = (ap.currentSong + 1) % len(ap.songs)
	if ap.isPlaying {
		ap.Play()
	}
}

func (ap *AudioPlayer) Previous() {
	if len(ap.songs) == 0 {
		return
	}

	if ap.currentSong == 0 {
		ap.currentSong = len(ap.songs) - 1
	} else {
		ap.currentSong--
	}

	if ap.isPlaying {
		ap.Play()
	}
}

func (ap *AudioPlayer) SetVolume(vol float64) {
	ap.volume = vol
	fmt.Printf("Volume set to: %.0f%%\n", vol*100)
}

func main() {

	// Set software renderer to avoid OpenGL issues on Windows
	os.Setenv("FYNE_RENDERER", "software")

	// Create a new Fyne application
	myApp := app.New()

	// Create a new window
	myWindow := myApp.NewWindow("Momos Music Player")

	// Set window size
	myWindow.Resize(fyne.NewSize(800, 600))

	// Create UI components
	titleLabel := widget.NewLabel("Momos Music Player")
	titleLabel.TextStyle.Bold = true

	playButton := widget.NewButton("▶️ Play", func() {
		fmt.Println("Play button clicked")
	})

	pauseButton := widget.NewButton("⏸️ Pause", func() {
		fmt.Println("Pause button clicked")
	})

	stopButton := widget.NewButton("⏹️ Stop", func() {
		fmt.Println("Stop button clicked")
	})

	nextButton := widget.NewButton("⏭️ Next", func() {
		fmt.Println("Next button clicked")
	})

	// Create Load Files button (moved here after songInfo is defined)
	loadButton := widget.NewButton("📁 Load Files", func() {
		dialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				fmt.Printf("Error opening file: %v\n", err)
				return
			}
			if reader == nil {
				return
			}

			// Check if file is supported
			filename := reader.URI().Path()
			ext := strings.ToLower(filepath.Ext(filename))
			if ext != ".mp3" && ext != ".wav" {
				fmt.Printf("Unsupported file format: %s\n", ext)
				return
			}

			// Add to playlist
			audioPlayer.songs = append(audioPlayer.songs, filename)
			fmt.Printf("Added to playlist: %s\n", filepath.Base(filename))

			// Update song info display
			if len(audioPlayer.songs) > 0 {
				current := audioPlayer.songs[audioPlayer.currentSong]
				audioPlayer.songInfo.SetText(fmt.Sprintf("Ready to play: %s", filepath.Base(current)))
			}
		}, myWindow)

		dialog.SetFilter(storage.NewExtensionFileFilter([]string{".mp3", ".wav"}))
		dialog.Show()
	})

	folderButton := widget.NewButton("📁 Open Folder", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				fmt.Printf("Error opening folder: %v\n", err)
				return
			}
			if uri == nil {
				return
			}

			files, err := scanDirectory(uri.Path())
			if err != nil {
				fmt.Printf("Error scanning directory: %v\n", err)
				return
			}

			audioPlayer.songs = nil
			audioPlayer.currentSong = 0

			audioPlayer.songs = append(audioPlayer.songs, files...)

			if len(audioPlayer.songs) > 0 {
				current := audioPlayer.songs[0]
				audioPlayer.songInfo.SetText(fmt.Sprintf("Ready to play: %s", filepath.Base(current)))
				fmt.Printf("Added %d songs to playist\n", len(files))
			}

		}, myWindow)
	})

	// Create playback controls container
	controls := container.NewHBox(
		loadButton,
		folderButton,
		audioPlayer.nextButton,
		audioPlayer.prevButton,
		playButton,
		pauseButton,
		stopButton,
	)

	// Create volume slider
	volumeSlider := widget.NewSlider(0, 100)
	volumeSlider.Value = 50
	volumeSlider.OnChanged = func(value float64) {
		fmt.Printf("Volume: %.0f%%\n", value)
	}

	// Create progress bar
	progressBar := widget.NewProgressBar()
	progressBar.Value = 0

	// Create song info label
	songInfo := widget.NewLabel("No song loaded")
	songInfo.Wrapping = fyne.TextWrapWord

	// Update button handlers to use audio player (now that songInfo is available)
	playButton.OnTapped = func() {
		audioPlayer.Play()
		if len(audioPlayer.songs) > 0 {
			current := audioPlayer.songs[audioPlayer.currentSong]
			songInfo.SetText(fmt.Sprintf("Playing: %s", filepath.Base(current)))
		}
	}

	pauseButton.OnTapped = func() {
		audioPlayer.Pause()
	}

	stopButton.OnTapped = func() {
		audioPlayer.Stop()
		songInfo.SetText("Stopped")
	}

	nextButton.OnTapped = func() {
		audioPlayer.Next()
		if len(audioPlayer.songs) > 0 {
			current := audioPlayer.songs[audioPlayer.currentSong]
			songInfo.SetText(fmt.Sprintf("Ready: %s", filepath.Base(current)))
		}
	}

	audioPlayer.prevButton.OnTapped = func() {
		audioPlayer.Previous()
		if len(audioPlayer.songs) > 0 {
			current := audioPlayer.songs[audioPlayer.currentSong]
			songInfo.SetText(fmt.Sprintf("Ready: %s", filepath.Base(current)))
		}
	}

	// Update volume slider to use audio player
	volumeSlider.OnChanged = func(value float64) {
		audioPlayer.SetVolume(value / 100.0) // Convert percentage to 0.0-1.0 range
	}

	// Create playlist area
	playlist := widget.NewList(
		func() int { return 0 }, // No songs yet
		func() fyne.CanvasObject {
			return widget.NewLabel("Song name")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			// Will be implemented when we have songs
		},
	)

	// Create main layout
	mainContent := container.NewBorder(
		container.NewVBox(
			titleLabel,
			songInfo,
			progressBar,
		),
		container.NewHBox(
			widget.NewLabel("Volume:"),
			volumeSlider,
		),
		nil, // left
		nil, // right
		container.NewVBox(
			widget.NewCard("Playlist", "", playlist),
			controls,
		),
	)

	// Set the content and show the window
	myWindow.SetContent(mainContent)
	myWindow.ShowAndRun()
}
