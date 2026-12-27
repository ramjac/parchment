package termimg

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// noisePNG encodes a deterministic incompressible image of the given size.
func noisePNG(t testing.TB, width, height int) []byte {
	t.Helper()
	pixels := image.NewNRGBA(image.Rect(0, 0, width, height))
	state := uint32(0x12345678)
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
	return encoded.Bytes()
}

// solidPNG encodes a highly compressible image of the given size.
func solidPNG(t testing.TB, width, height int) []byte {
	t.Helper()
	pixels := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixels.SetRGBA(x, y, color.RGBA{R: 32, G: 96, B: 160, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, pixels); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

// pngHeaderOnly builds a PNG with only an IHDR chunk claiming the given
// dimensions, so DecodeConfig can report them without any pixel data.
func pngHeaderOnly(width, height int) []byte {
	var out bytes.Buffer
	out.WriteString("\x89PNG\r\n\x1a\n")
	var ihdr bytes.Buffer
	_ = binary.Write(&ihdr, binary.BigEndian, uint32(width))
	_ = binary.Write(&ihdr, binary.BigEndian, uint32(height))
	ihdr.Write([]byte{8, 6, 0, 0, 0}) // 8-bit RGBA, no interlace
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(ihdr.Len()))
	out.Write(length[:])
	out.WriteString("IHDR")
	out.Write(ihdr.Bytes())
	var crc [4]byte
	binary.BigEndian.PutUint32(crc[:], crc32.ChecksumIEEE(append([]byte("IHDR"), ihdr.Bytes()...)))
	out.Write(crc[:])
	return out.Bytes()
}

// TestDecodeImageRejectsOversizedDimensionsWithoutDecoding checks that a
// header claiming more than the pixel cap is refused before any pixel
// allocation happens.
func TestDecodeImageRejectsOversizedDimensionsWithoutDecoding(t *testing.T) {
	if _, err := DecodeImage(pngHeaderOnly(4097, 4096)); err == nil ||
		err.Error() != "image dimensions exceed terminal limits" {
		t.Fatalf("DecodeImage(4097x4096 header) = %v, want dimension rejection", err)
	}
	if _, err := DecodeImage(pngHeaderOnly(4096, 4096)); err == nil {
		t.Fatal("DecodeImage(4096x4096 header) unexpectedly succeeded without pixel data")
	}
}

// TestNearLimitImagesDecodeAndRender exercises the two near-limit shapes:
// an incompressible image just under the 10 MiB encoded limit, and a
// compressible image at the 16,777,216-pixel cap whose decoded form is
// 64 MiB of RGBA.
func TestNearLimitImagesDecodeAndRender(t *testing.T) {
	noise := noisePNG(t, 1560, 1560)
	if len(noise) > 10<<20 {
		t.Fatalf("noise fixture encodes to %d bytes, over the 10 MiB per-image limit", len(noise))
	}
	solid := solidPNG(t, 4096, 4096)
	if len(solid) > 10<<20 {
		t.Fatalf("solid fixture encodes to %d bytes, over the 10 MiB per-image limit", len(solid))
	}
	t.Logf("noise 1560x1560 encodes to %d bytes; solid 4096x4096 encodes to %d bytes", len(noise), len(solid))
	for name, data := range map[string][]byte{"noise": noise, "solid": solid} {
		img, err := DecodeImage(data)
		if err != nil {
			t.Fatalf("%s: DecodeImage: %v", name, err)
		}
		for _, protocol := range []GraphicsProtocol{ProtocolNone, ProtocolKitty, ProtocolITerm2, ProtocolSixel} {
			rendered, rows := RenderPixels(img, 80, 24, protocol)
			if rendered == "" || rows == 0 {
				t.Fatalf("%s protocol %d rendered nothing", name, protocol)
			}
		}
	}
}

// BenchmarkImageDecodeAndRender measures decode plus protocol encoding for
// representative and near-limit images. The encoded fixture is built once
// outside the timed loop; each iteration decodes from the encoded bytes.
func BenchmarkImageDecodeAndRender(b *testing.B) {
	fixtures := map[string][]byte{
		"Noise512":  noisePNG(b, 512, 512),
		"Noise1560": noisePNG(b, 1560, 1560),
		"Solid4096": solidPNG(b, 4096, 4096),
	}
	protocols := map[string]GraphicsProtocol{
		"HalfBlock": ProtocolNone, "Kitty": ProtocolKitty,
		"ITerm2": ProtocolITerm2, "Sixel": ProtocolSixel,
	}
	for name, data := range fixtures {
		for protocolName, protocol := range protocols {
			b.Run(name+"/"+protocolName, func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					img, err := DecodeImage(data)
					if err != nil {
						b.Fatal(err)
					}
					if rendered, rows := RenderPixels(img, 80, 24, protocol); rendered == "" || rows == 0 {
						b.Fatalf("%s/%s rendered nothing", name, protocolName)
					}
				}
			})
		}
	}
}
