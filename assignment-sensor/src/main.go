// src/main.go
package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const defaultLog = "/tmp/assignment_sensor.log"
const fallbackLog = "/var/tmp/assignment_sensor.log"
const defaultDevice = "/dev/urandom"

func isoTimestampMs(t time.Time) string {
	// produce 2025-10-02T21:34:12.123Z
	ms := t.UTC().UnixNano() / 1e6
	sec := ms / 1000
	msec := ms % 1000
	return fmt.Sprintf("%s.%03dZ", time.Unix(sec, 0).UTC().Format("2006-01-02T15:04:05"), msec)
}

func openLogFile(path string) (*os.File, string, error) {
	// try requested path
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err == nil {
		return f, path, nil
	}
	// if path is under /tmp try /var/tmp replacement
	if strings.HasPrefix(path, "/tmp") {
		alt := strings.Replace(path, "/tmp", "/var/tmp", 1)
		f2, err2 := os.OpenFile(alt, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err2 == nil {
			return f2, alt, nil
		}
	}
	// fallback generic
	f3, err3 := os.OpenFile(fallbackLog, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err3 == nil {
		return f3, fallbackLog, nil
	}
	return nil, "", fmt.Errorf("could not open log (tried %s, var/tmp, and %s): %v / %v / %v", path, fallbackLog, err, nil, err3)
}

func readSampleFromDevice(dev *os.File, n int) ([]byte, error) {
	buf := make([]byte, n)
	if dev == nil {
		// internal PRNG fallback
		_, err := rand.Read(buf)
		return buf, err
	}
	// read device (may block if device blocks)
	readBytes, err := dev.Read(buf)
	if err != nil {
		return nil, err
	}
	if readBytes != n {
		return nil, fmt.Errorf("short read from device: got %d want %d", readBytes, n)
	}
	return buf, nil
}

func formatValueHex(b []byte) string {
	return "0x" + strings.ToUpper(hex.EncodeToString(b))
}

func main() {
	interval := flag.Int("interval", 5, "sampling interval in seconds")
	logfile := flag.String("logfile", defaultLog, "log file path (default /tmp/assignment_sensor.log)")
	device := flag.String("device", defaultDevice, "device path to read raw bytes (if absent, internal PRNG used). If you explicitly set --device to a non-existent file the program will fail.")
	sampleBytes := flag.Int("sample-bytes", 4, "number of bytes to sample (1-8). Will be hex-printed.")
	flag.Parse()

	// detect whether user explicitly set --device
	deviceSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "device" {
			deviceSet = true
		}
	})

	// validate sampleBytes
	if *sampleBytes < 1 {
		*sampleBytes = 1
	}
	if *sampleBytes > 8 {
		*sampleBytes = 8
	}

	// Open device if specified / available
	var devFile *os.File
	if _, err := os.Stat(*device); err == nil {
		df, err := os.Open(*device)
		if err != nil {
			log.Fatalf("ERROR opening device %s: %v", *device, err)
		}
		devFile = df
	} else {
		if deviceSet {
			// user explicitly requested a device that doesn't exist -> fail fast
			fmt.Fprintf(os.Stderr, "FATAL: requested device %s does not exist\n", *device)
			os.Exit(1)
		} else {
			// not explicitly set: fallback to internal PRNG (non-fatal)
			devFile = nil
			log.Printf("Note: device %s not available; falling back to internal PRNG\n", *device)
		}
	}

	// open logfile (with fallback)
	fh, actualPath, err := openLogFile(*logfile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: %v\n", err)
		os.Exit(1)
	}
	defer fh.Close()
	writer := bufio.NewWriter(fh)
	log.Printf("Logging to %s (interval=%ds, sample-bytes=%d)\n", actualPath, *interval, *sampleBytes)

	// Setup signal handling
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(time.Duration(*interval) * time.Second)
	defer ticker.Stop()

loop:
	for {
		select {
		case <-ticker.C:
			// sample
			b, err := readSampleFromDevice(devFile, *sampleBytes)
			if err != nil {
				// log error line but continue (unless you prefer to exit)
				fmt.Fprintf(os.Stderr, "ERROR sampling device: %v\n", err)
				continue
			}
			line := fmt.Sprintf("%s | %s\n", isoTimestampMs(time.Now()), formatValueHex(b))
			_, err = writer.WriteString(line)
			if err != nil {
				// try to flush and sync; but if writing fails treat as non-fatal
				fmt.Fprintf(os.Stderr, "ERROR writing log: %v\n", err)
				continue
			}
			writer.Flush()
			fh.Sync()
		case s := <-sigCh:
			log.Printf("Received signal %v: shutting down gracefully\n", s)
			// flush and exit 0
			writer.Flush()
			fh.Sync()
			break loop
		}
	}

	log.Println("Exited cleanly")
}
