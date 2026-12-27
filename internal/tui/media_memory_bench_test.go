package tui

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/tui/termimg"
)

// mediaPagingImages builds count deterministic noise PNGs of size x size.
// Noise is used so PNG encoding stays close to the raw pixel size, which
// makes the encoded-size limit reachable at modest pixel counts.
func mediaPagingImages(t testing.TB, count, size int) []artifact.Image {
	t.Helper()
	var images []artifact.Image
	state := uint32(0x9e3779b9)
	for i := 0; i < count; i++ {
		pixels := image.NewNRGBA(image.Rect(0, 0, size, size))
		for p := 0; p < len(pixels.Pix); p += 4 {
			for c := 0; c < 3; c++ {
				state ^= state << 13
				state ^= state >> 17
				state ^= state << 5
				pixels.Pix[p+c] = byte(state)
			}
			pixels.Pix[p+3] = 255
		}
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, pixels); err != nil {
			t.Fatal(err)
		}
		img, err := artifact.NewImage(encoded.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		images = append(images, img)
	}
	return images
}

func mediaPagingWorkload(t testing.TB, images []artifact.Image) (document.Document, presentation.Presentation) {
	t.Helper()
	var body, deck strings.Builder
	body.WriteString("# Illustrated document\n\n")
	deck.WriteString("# Illustrated deck\n\n")
	for i, img := range images {
		fmt.Fprintf(&body, "## Image %d\n\n![Illustration](%s)\n\n", i+1, img.Name)
		fmt.Fprintf(&deck, "## Image %d\n\n.image %s 8 24\n\n", i+1, img.Name)
	}
	return document.Document{Body: body.String(), Images: images, Layout: document.DefaultLayout()},
		presentation.Presentation{Source: deck.String(), Images: images}
}

func mediaProtocolEnv(t testing.TB, protocol string) {
	t.Helper()
	t.Setenv("TMUX", "")
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("LC_TERMINAL", "")
	t.Setenv("TERM", "dumb")
	switch protocol {
	case "kitty":
		t.Setenv("KITTY_WINDOW_ID", "1")
	case "iterm":
		t.Setenv("TERM_PROGRAM", "iTerm.app")
	case "sixel":
		t.Setenv("TERM", "xterm-sixel")
	}
}

func mediaProtocolPrefix(protocol string) string {
	switch protocol {
	case "kitty":
		return "\x1b_G"
	case "iterm":
		return "\x1b]1337;File="
	case "sixel":
		return "\x1bP0;1;0q"
	default:
		return "▀"
	}
}

func pageDocumentReader(t testing.TB, screen *documentsScreen, images []artifact.Image) {
	t.Helper()
	if !screen.reading || screen.errMessage != "" || len(screen.readerRows) == 0 {
		t.Fatalf("document reader setup failed: reading=%v err=%q rows=%d", screen.reading, screen.errMessage, len(screen.readerRows))
	}
	for i := range screen.readerRows {
		screen.gotoSection(i)
		_ = screen.view("")
	}
	if len(screen.imageState.prepared) != len(images) {
		t.Fatalf("prepared %d images, want %d", len(screen.imageState.prepared), len(images))
	}
	if screen.imageState.imageBytes > maxReaderImageBytes {
		t.Fatalf("retained scaled image bytes = %d, want <= %d", screen.imageState.imageBytes, maxReaderImageBytes)
	}
}

func pagePresentation(t testing.TB, model *presentationModel, images []artifact.Image) {
	t.Helper()
	pages := model.pageCount()
	for page := 0; page < pages; page++ {
		model.goToPage(page)
		view := model.View().Content
		if page > 0 && !strings.Contains(view, mediaProtocolPrefix(mediaProtocolName())) {
			t.Fatalf("page %d did not render its image with the active protocol", page)
		}
	}
	if len(model.imageRenderCache) == 0 {
		t.Fatal("presentation image render cache is empty after paging")
	}
	if len(model.imageRenderCache) > maxPresentationImageCacheEntries ||
		model.imageRenderCacheBytes > maxPresentationImageCacheBytes {
		t.Fatalf("presentation cache exceeds bounds: entries=%d bytes=%d",
			len(model.imageRenderCache), model.imageRenderCacheBytes)
	}
}

// mediaProtocolName reports the protocol forced by the current environment,
// for use in paging assertions.
func mediaProtocolName() string {
	switch termimg.DetectProtocol() {
	case termimg.ProtocolKitty:
		return "kitty"
	case termimg.ProtocolITerm2:
		return "iterm"
	case termimg.ProtocolSixel:
		return "sixel"
	default:
		return "halfblock"
	}
}

func heapStats() (heapAlloc, heapInuse uint64) {
	runtime.GC()
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc, stats.HeapInuse
}

// TestMediaPagingRetainedMemory pages through every image once, forces GC,
// and checks that retained application state stays within its bounds and
// that a second pass is served from cache without growing retention.
func TestMediaPagingRetainedMemory(t *testing.T) {
	for _, protocol := range []string{"halfblock", "kitty", "iterm", "sixel"} {
		t.Run(protocol, func(t *testing.T) {
			mediaProtocolEnv(t, protocol)
			images := mediaPagingImages(t, 8, 256)
			doc, deck := mediaPagingWorkload(t, images)

			beforeAlloc, _ := heapStats()
			screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
			screen.resize(80, 24)
			screen.startReading(doc)
			pageDocumentReader(t, screen, images)
			afterDocAlloc, _ := heapStats()

			model := newPresentationModel(nil, "", Theme{}, 10)
			_, _ = model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			model.setItem(deck)
			pagePresentation(t, model, images)
			cacheBytes, cacheEntries := model.imageRenderCacheBytes, len(model.imageRenderCache)
			afterDeckAlloc, _ := heapStats()

			pagePresentation(t, model, images)
			if model.imageRenderCacheBytes != cacheBytes || len(model.imageRenderCache) != cacheEntries {
				t.Fatalf("second paging pass changed the render cache: bytes %d -> %d, entries %d -> %d",
					cacheBytes, model.imageRenderCacheBytes, cacheEntries, len(model.imageRenderCache))
			}
			t.Logf("%s: heap after document paging %+d KiB, presentation paging increment %+d KiB; presentation cache %d entries / %d bytes; document scaled bytes %d",
				protocol, int64(afterDocAlloc-beforeAlloc)>>10, int64(afterDeckAlloc-afterDocAlloc)>>10,
				cacheEntries, cacheBytes, screen.imageState.imageBytes)
		})
	}
}

// TestPresentationImageRenderCacheEvictsBeyondEntryBound pages through more
// distinct images than the cache holds and checks LRU eviction.
func TestPresentationImageRenderCacheEvictsBeyondEntryBound(t *testing.T) {
	mediaProtocolEnv(t, "kitty")
	images := mediaPagingImages(t, maxPresentationImageCacheEntries+16, 128)
	_, deck := mediaPagingWorkload(t, images)
	model := newPresentationModel(nil, "", Theme{}, 10)
	_, _ = model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	model.setItem(deck)
	pagePresentation(t, model, images)
	if len(model.imageRenderCache) != maxPresentationImageCacheEntries {
		t.Fatalf("cache holds %d entries after paging %d images, want %d",
			len(model.imageRenderCache), len(images), maxPresentationImageCacheEntries)
	}
	for _, img := range images[:len(images)-maxPresentationImageCacheEntries] {
		for key := range model.imageRenderCache {
			if strings.HasPrefix(key, img.Name+":") {
				t.Fatalf("evicted entry for %s is still retained as %s", img.Name, key)
			}
		}
	}
}

// BenchmarkMediaPaging pages through every image in a document reader and
// every slide in a presentation, once per iteration. Fixture generation is
// outside the timed section; run each selector in a fresh process with
// /usr/bin/time -v to measure peak RSS, since benchmark allocations do not
// report retained or peak memory.
func BenchmarkMediaPaging(b *testing.B) {
	if os.Getenv("PARCHMENT_BENCH_MEDIA") != "1" {
		b.Skip("set PARCHMENT_BENCH_MEDIA=1 to generate the image workload")
	}
	images := benchmarkMediaImages(b)
	doc, deck := mediaPagingWorkload(b, images)
	for _, protocol := range []string{"halfblock", "kitty", "iterm", "sixel"} {
		for _, size := range []struct{ width, height int }{{80, 24}, {120, 40}} {
			b.Run("Document/"+protocol+fmt.Sprintf("/%dx%d", size.width, size.height), func(b *testing.B) {
				mediaProtocolEnv(b, protocol)
				b.ReportAllocs()
				for range b.N {
					screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
					screen.resize(size.width, size.height)
					screen.startReading(doc)
					for i := range screen.readerRows {
						screen.gotoSection(i)
						_ = screen.view("")
					}
					if len(screen.imageState.prepared) != len(images) {
						b.Fatalf("prepared %d images, want %d", len(screen.imageState.prepared), len(images))
					}
				}
			})
			b.Run("Presentation/"+protocol+fmt.Sprintf("/%dx%d", size.width, size.height), func(b *testing.B) {
				mediaProtocolEnv(b, protocol)
				b.ReportAllocs()
				for range b.N {
					model := newPresentationModel(nil, "", Theme{}, 10)
					_, _ = model.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
					model.setItem(deck)
					for page := 0; page < model.pageCount(); page++ {
						model.goToPage(page)
						view := model.View().Content
						if page > 0 && !strings.Contains(view, mediaProtocolPrefix(protocol)) &&
							!strings.Contains(ansi.Strip(view), "▀") {
							b.Fatalf("page %d did not render its image", page)
						}
					}
				}
			})
		}
	}
}
