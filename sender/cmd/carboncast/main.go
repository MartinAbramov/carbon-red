// carboncast: reads H.264 (Annex B) from stdin and mirrors it to one AirPlay receiver.
// Built on doubletake (see COPYING). Prints one event per line for the launcher.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"doubletake/internal/airplay"
)

func say(kind, format string, a ...interface{}) {
	fmt.Printf("%s %s\n", kind, strings.ReplaceAll(fmt.Sprintf(format, a...), "\n", " "))
}

func open(ctx context.Context, host string, port, fps int, noAudio bool) (*airplay.AirPlayClient, *airplay.MirrorSession, error) {
	c := airplay.NewAirPlayClient(host, port)
	if err := c.Connect(ctx); err != nil {
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	fail := func(step string, err error) (*airplay.AirPlayClient, *airplay.MirrorSession, error) {
		c.Close()
		return nil, nil, fmt.Errorf("%s: %w", step, err)
	}
	info, err := c.GetInfo()
	if err != nil {
		return fail("info", err)
	}
	w, h := info.DisplaySize()
	say("LOG", "receiver %s model %s display %dx%d", info.Name, info.Model, w, h)
	if info.RequiresPassword() || info.RequiresPINPairing() {
		return fail("pair", errors.New("receiver asks for a code"))
	}
	if err := c.Pair(ctx, ""); err != nil {
		return fail("pair", err)
	}
	if c.FpEkey == nil {
		if err := c.FairPlaySetup(ctx); err != nil && !errors.Is(err, airplay.ErrFairPlayUnsupported) {
			return fail("fairplay", err)
		}
	}
	m, err := c.SetupMirror(ctx, airplay.StreamConfig{FPS: fps, NoAudio: noAudio})
	if err != nil {
		return fail("setup", err)
	}
	return c, m, nil
}

type counter struct {
	r io.Reader
	n int64
}

func (c *counter) Read(p []byte) (int, error) { n, err := c.r.Read(p); c.n += int64(n); return n, err }

func main() {
	if len(os.Args) == 2 && os.Args[1] == "hello" {
		say("HELLO", "carboncast 1")
		return
	}
	if len(os.Args) < 4 {
		say("END", "usage: carboncast host port[,port] fps")
		os.Exit(2)
	}
	log.SetOutput(io.Discard)
	log.SetFlags(0)
	if len(os.Args) > 4 && os.Args[4] == "debug" {
		airplay.DebugMode = true
		log.SetOutput(os.Stderr)
	}
	airplay.SetTargetLatency(100 * time.Millisecond)
	fps, _ := strconv.Atoi(os.Args[3])
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var c *airplay.AirPlayClient
	var m *airplay.MirrorSession
	var err error
	for _, p := range strings.Split(os.Args[2], ",") {
		port, _ := strconv.Atoi(p)
		if port <= 0 {
			continue
		}
		for _, noAudio := range []bool{true, false} {
			c, m, err = open(ctx, os.Args[1], port, fps, noAudio)
			if err == nil {
				say("LOG", "port %d accepted, audio channel %v", port, !noAudio)
				break
			}
			say("LOG", "port %d: %v", port, err)
			if strings.HasPrefix(err.Error(), "connect:") {
				break
			}
			time.Sleep(700 * time.Millisecond)
		}
		if err == nil {
			break
		}
	}
	if err != nil || m == nil {
		say("END", "no connection: %v", err)
		os.Exit(1)
	}
	defer c.Close()
	defer m.Close()
	say("READY", "data %d", m.DataPort)
	in := &counter{r: os.Stdin}
	go func() {
		var last int64
		for {
			time.Sleep(3 * time.Second)
			say("SENT", "%d", (in.n-last)/3)
			last = in.n
		}
	}()
	err = m.StreamFrames(ctx, in, 0)
	say("END", "stream: %v", err)
}
