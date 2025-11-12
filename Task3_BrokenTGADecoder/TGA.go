package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"
)

type TGAHeader struct {
	IDLength        byte
	ColorMapType    byte
	ImageType       byte
	ColorMapSpec    [5]byte
	XOrigin         uint16
	YOrigin         uint16
	Width           uint16
	Height          uint16
	PixelDepth      byte
	ImageDescriptor byte
}

func skipColorMapIfPresent(file *os.File, h *TGAHeader) error {
	if h.ColorMapType == 0 {
		return nil
	}
	firstIndex := binary.LittleEndian.Uint16(h.ColorMapSpec[0:2])
	length := binary.LittleEndian.Uint16(h.ColorMapSpec[2:4])
	entrySizeBits := h.ColorMapSpec[4]
	if length == 0 || entrySizeBits == 0 {
		return nil
	}
	if entrySizeBits%8 != 0 {
		return fmt.Errorf("unsupported color map entry size: %d bits", entrySizeBits)
	}
	entryBytes := int(entrySizeBits / 8)
	skip := int64(int(length)*entryBytes - int(firstIndex)*entryBytes)
	if skip < 0 {
		skip = 0
	}
	_, err := file.Seek(skip, io.SeekCurrent)
	return err
}

func readUncompressed(file *os.File, buf []byte) error {
	_, err := io.ReadFull(file, buf)
	return err
}

func readRLE(file *os.File, pixelCount int, bytesPerPixel int, pixelData []byte) error {
	out := 0
	tmpPixel := make([]byte, bytesPerPixel)
	for out < pixelCount*bytesPerPixel {
		var header [1]byte
		if _, err := io.ReadFull(file, header[:]); err != nil {
			return fmt.Errorf("failed to read RLE packet header: %w", err)
		}
		h := header[0]
		if h&0x80 != 0 {
			runLen := int(h&0x7F) + 1
			if _, err := io.ReadFull(file, tmpPixel); err != nil {
				return fmt.Errorf("failed to read RLE pixel: %w", err)
			}
			for i := 0; i < runLen; i++ {
				if out+bytesPerPixel > len(pixelData) {
					return fmt.Errorf("RLE write overflow")
				}
				copy(pixelData[out:out+bytesPerPixel], tmpPixel[:bytesPerPixel])
				out += bytesPerPixel
			}
		} else {
			rawLen := int(h&0x7F) + 1
			toRead := rawLen * bytesPerPixel
			if out+toRead > len(pixelData) {
				return fmt.Errorf("RLE raw write overflow")
			}
			if _, err := io.ReadFull(file, pixelData[out:out+toRead]); err != nil {
				return fmt.Errorf("failed to read RLE raw pixels: %w", err)
			}
			out += toRead
		}
	}
	return nil
}

func main() {
	filename := "test_uncompressed.tga"
	if len(os.Args) > 1 {
		filename = os.Args[1]
	}

	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("Error opening file '%s': %v\n", filename, err)
		return
	}
	defer file.Close()

	var header TGAHeader

	if err := binary.Read(file, binary.LittleEndian, &header); err != nil {
		fmt.Printf("Error reading header: %v\n", err)
		return
	}

	fmt.Printf("Header: ImageType=%d Width=%d Height=%d PixelDepth=%d IDLength=%d ColorMapType=%d\n",
		header.ImageType, header.Width, header.Height, header.PixelDepth, header.IDLength, header.ColorMapType)
	if header.IDLength > 0 {
		if _, err := file.Seek(int64(header.IDLength), io.SeekCurrent); err != nil {
			fmt.Printf("Error seeking past ID field: %v\n", err)
			return
		}
	}

	if err := skipColorMapIfPresent(file, &header); err != nil {
		fmt.Printf("Error skipping color map: %v\n", err)
		return
	}

	if header.PixelDepth%8 != 0 {
		fmt.Printf("Unsupported pixel depth: %d (must be multiple of 8)\n", header.PixelDepth)
		return
	}
	bytesPerPixel := int(header.PixelDepth / 8)
	pixelCount := int(header.Width) * int(header.Height)
	if pixelCount == 0 {
		fmt.Println("Zero-sized image.")
		return
	}

	pixelData := make([]byte, pixelCount*bytesPerPixel)

	switch header.ImageType {
	case 2:
		log.Println("Parsing uncompressed image data...")
		if err := readUncompressed(file, pixelData); err != nil {
			fmt.Printf("Error reading pixel data: %v\n", err)
			return
		}
	case 10:
		log.Println("Parsing RLE-compressed image data...")
		if err := readRLE(file, pixelCount, bytesPerPixel, pixelData); err != nil {
			fmt.Printf("Error decoding RLE: %v\n", err)
			return
		}
	default:
		fmt.Printf("Unsupported or unhandled image type: %d\n", header.ImageType)
		return
	}
	if bytesPerPixel >= 3 {
		if bytesPerPixel == 3 {
			fmt.Printf("First pixel (B G R): %d %d %d\n", pixelData[0], pixelData[1], pixelData[2])
		} else {
			fmt.Printf("First pixel (B G R A): %d %d %d %d\n", pixelData[0], pixelData[1], pixelData[2], pixelData[3])
		}
	} else {
		fmt.Println("First pixel raw:", pixelData[0:bytesPerPixel])
	}

	fmt.Println("Parsing complete. (header & pixel data read successfully)")
}
