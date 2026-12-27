package tui

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/artifactfile"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/filerepo"
	"github.com/ramjac/parchment/internal/presentation"
)

// nearLimitMediaImages builds enough noise images that the serialized
// artifacts approach the 32 MiB per-artifact limit.
func nearLimitMediaImages(t testing.TB) []artifact.Image {
	t.Helper()
	images := mediaPagingImages(t, 28, 512)
	total := 0
	for _, img := range images {
		total += len(img.Data)
	}
	if total <= 20<<20 {
		t.Fatalf("near-limit fixture encodes to %d bytes, want > 20 MiB raw", total)
	}
	return images
}

func TestMediaPagingNearArtifactLimit(t *testing.T) {
	images := nearLimitMediaImages(t)
	doc, deck := mediaPagingWorkload(t, images)

	repo, err := filerepo.New(t.TempDir(), filerepo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "near-limit.md")
	if _, err := document.NewService(repo, 10).Create(context.Background(), path, document.Draft{
		Body: doc.Body, Layout: doc.Layout, Images: images,
	}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) <= 24<<20 || len(data) > artifactfile.MaxFileSize {
		t.Fatalf("serialized document = %d bytes, want in (24 MiB, %d]", len(data), artifactfile.MaxFileSize)
	}

	id, err := artifact.NewID(artifact.PresentationKind)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	deck.Artifact = artifact.Artifact{
		ID: id, Kind: artifact.PresentationKind, Path: "near-limit-deck.md",
		CreatedAt: now, ModifiedAt: now, FormatVersion: artifact.FormatVersion,
	}
	deck.Version = presentation.FileVersion
	encoded, err := presentation.Encode(deck)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) <= 24<<20 || len(encoded) > artifactfile.MaxFileSize {
		t.Fatalf("serialized deck = %d bytes, want in (24 MiB, %d]", len(encoded), artifactfile.MaxFileSize)
	}

	for _, protocol := range []string{"halfblock", "kitty"} {
		t.Run(protocol, func(t *testing.T) {
			mediaProtocolEnv(t, protocol)
			screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
			screen.resize(80, 24)
			screen.startReading(doc)
			pageDocumentReader(t, screen, images)
			model := newPresentationModel(nil, "", Theme{}, 10)
			_, _ = model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			model.setItem(deck)
			pagePresentation(t, model, images)
		})
	}
}

// TestMediaPagingPostPagingRSS runs each protocol/model combination in a
// fresh process and records resident memory after paging completes, which
// peak-RSS benchmark runs cannot isolate.
func TestMediaPagingPostPagingRSS(t *testing.T) {
	for _, protocol := range []string{"halfblock", "kitty", "iterm", "sixel"} {
		for _, model := range []string{"document", "presentation"} {
			t.Run(protocol+"/"+model, func(t *testing.T) {
				cmd := exec.Command(os.Args[0], "-test.run=^TestMediaPagingPostPagingRSSHelper$", "-test.v", "-test.count=1")
				cmd.Env = append(os.Environ(),
					"PARCHMENT_MEDIA_RSS_HELPER="+protocol+":"+model, "TMUX=", "PARCHMENT_BENCH_MEDIA=1")
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("helper process failed: %v\n%s", err, out)
				}
				for _, line := range strings.Split(string(out), "\n") {
					if idx := strings.Index(line, "MEDIA_POST_PAGING_RSS_KIB "); idx >= 0 {
						num := strings.Fields(line[idx+len("MEDIA_POST_PAGING_RSS_KIB "):])[0]
						if _, convErr := strconv.Atoi(num); convErr != nil {
							t.Fatalf("unparsable RSS line %q", line)
						}
						t.Logf("MEDIA_POST_PAGING_RSS_KIB %s", num)
						return
					}
				}
				t.Fatalf("helper did not report post-paging RSS:\n%s", out)
			})
		}
	}
}

func TestMediaPagingPostPagingRSSHelper(t *testing.T) {
	spec := os.Getenv("PARCHMENT_MEDIA_RSS_HELPER")
	if spec == "" {
		t.Skip("helper process only")
	}
	protocol, model, ok := strings.Cut(spec, ":")
	if !ok {
		t.Fatal("bad PARCHMENT_MEDIA_RSS_HELPER value")
	}
	mediaProtocolEnv(t, protocol)
	images := mediaPagingImages(t, 8, 256)
	doc, deck := mediaPagingWorkload(t, images)
	switch model {
	case "document":
		screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
		screen.resize(80, 24)
		screen.startReading(doc)
		pageDocumentReader(t, screen, images)
	case "presentation":
		m := newPresentationModel(nil, "", Theme{}, 10)
		_, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		m.setItem(deck)
		pagePresentation(t, m, images)
	default:
		t.Fatalf("unknown model %q", model)
	}
	runtime.GC()
	runtime.GC()
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				t.Logf("MEDIA_POST_PAGING_RSS_KIB %s", fields[1])
				return
			}
		}
	}
	t.Fatal("VmRSS not found in /proc/self/status")
}
