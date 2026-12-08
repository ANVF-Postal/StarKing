package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ANVF-Postal/StarKing/internal/cockpit"
 "github.com/ANVF-Postal/StarKing/internal/bridge"
	"github.com/ANVF-Postal/StarKing/internal/render"
	"github.com/ANVF-Postal/StarKing/internal/sim"
	"github.com/ANVF-Postal/StarKing/internal/terminal"
)

func main() {
	fps := flag.Int("fps", 15, "maximum window frames per second (1..40)")
	modeOpt := flag.String("mode", "half", "window encoder: half, braille, ascii")
	colorOpt := flag.String("color", "true", "ANSI color: true, 256")
	snapshot := flag.Bool("snapshot", false, "print one ASCII scene without terminal control codes and exit")
	flag.Parse()
	if *fps < 1 || *fps > 40 {
		fmt.Fprintln(os.Stderr, "--fps must be 1..40")
		os.Exit(2)
	}
	var view cockpit.ViewMode
	switch strings.ToLower(*modeOpt) {
	case "half", "block":
		view = cockpit.HalfBlock
	case "braille":
		view = cockpit.Braille
	case "ascii":
		view = cockpit.ASCII
	default:
		fmt.Fprintln(os.Stderr, "--mode must be half, braille, or ascii")
		os.Exit(2)
	}
	var color terminal.ColorMode
	switch strings.ToLower(*colorOpt) {
	case "true", "24bit", "rgb":
		color = terminal.TrueColor
	case "256":
		color = terminal.Indexed256
	default:
		fmt.Fprintln(os.Stderr, "--color must be true or 256")
		os.Exit(2)
	}
	world := sim.NewWorld()
	renderer := render.NewRenderer(world.Asteroids)
	if *snapshot {
		printSnapshot(world, renderer)
		return
	}
	if err := run(world, renderer, view, color, *fps); err != nil {
		fmt.Fprintln(os.Stderr, "starking:", err)
		os.Exit(1)
	}
}
func printSnapshot(w *sim.World, r *render.Renderer) {
	width, height := 100, 32
	f := render.NewFrame(width*2, height*4)
	r.Render(f, w.Snapshot())
	s := terminal.NewScreen(width, height)
	cockpit.Encode(f, s, 0, 0, cockpit.ASCII)
	for y := 0; y < s.H; y++ {
		var line strings.Builder
		for x := 0; x < s.W; x++ {
			line.WriteRune(s.Cells[y*s.W+x].Ch)
		}
		fmt.Println(strings.TrimRight(line.String(), " "))
	}
	fmt.Printf("\nHDG %.1f  POSITION (%.1f, %.1f)  SPEED %.2f\n", w.Ship.Heading*180/math.Pi, w.Ship.Position.X, w.Ship.Position.Y, w.Ship.Velocity.Len())
}
func run(world *sim.World, renderer *render.Renderer, view cockpit.ViewMode, color terminal.ColorMode, fps int) error {
	raw, err := terminal.MakeRaw()
	if err != nil {
		return err
	}
	defer raw.Restore()
	terminal.EnterScreen()
	defer terminal.LeaveScreen()
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigs)
	input := make(chan byte, 128)
	go func() {
		reader := bufio.NewReader(os.Stdin)
		for {
			b, err := reader.ReadByte()
			if err != nil {
				close(input)
				return
			}
			select {
			case input <- b:
			default:
			}
		}
	}()

	baseTick := time.NewTicker(time.Second / 40)
	defer baseTick.Stop()
	resizeTick := time.NewTicker(250 * time.Millisecond)
	defer resizeTick.Stop()
	w, h, err := terminal.Size()
	if err != nil {
		return err
	}
	var frame *render.Frame
	writer := &terminal.DiffWriter{}
	last := time.Now()
	lastDraw := time.Time{}
	accumulator := 0.0
	lastBytes := 0
 _ = lastBytes
	message := "NAVIGATION SYSTEM ONLINE"
 _ = message
	lastArrival := -1
 station:=bridge.New()
 parser:=terminal.InputParser{}
	dirty := true
	
	var lastDisplayFPS float64
 _ = lastDisplayFPS
	draw := func(now time.Time) {
		vw, vh := cockpit.ViewSize(w, h)
  if station.Seat==bridge.Captain {vh=(h-10)*4;vw=(w-4)*2} else {vw,vh=0,0}
		if vw > 0 && vh > 0 {
			if frame == nil {
				frame = render.NewFrame(vw, vh)
			} else {
				frame.Resize(vw, vh)
			}
			renderer.Render(frame, world.Snapshot())
		}
		s := station.Render(w,h,world.Snapshot(),frame,view)
		n, err := writer.Flush(os.Stdout, s, color)
		if err == nil {
			lastBytes = n
		}
		if !lastDraw.IsZero() {
			elapsed := now.Sub(lastDraw).Seconds()
			if elapsed > 0 {
				lastDisplayFPS = 1 / elapsed
			}
		}
		lastDraw = now
		dirty = false
	}
	draw(time.Now())
	handle := func(b byte) bool {
		switch b {
		case 'q', 'Q', 3, 4:
			return true
		case '\t':
   if station.Seat==bridge.Captain {station.Seat=bridge.Navigation}else{station.Seat=bridge.Captain}
   writer.Invalidate()
  case 'a', 'A':
			world.Turn(-7)
			message = "YAW PORT"
		case 'd', 'D':
			world.Turn(7)
			message = "YAW STARBOARD"
		case 'w', 'W':
			world.ChangeThrottle(.1)
			message = "THROTTLE INCREASED"
		case 's', 'S':
			world.ChangeThrottle(-.1)
			message = "THROTTLE DECREASED"
		case 'x', 'X':
			world.CutThrottle()
			message = "THROTTLE CUT"
		case 'n', 'N':
			world.CycleTarget()
			if len(world.Destinations)>0 {
				message = "NAV TARGET: "+world.Destinations[world.Target].Name
			}
			lastArrival = -1
		case 'm', 'M':
			view = view.Next()
			message = "VIEW ENCODER CHANGED"
			writer.Invalidate()
		case 'c', 'C':
			if color == terminal.TrueColor {
				color = terminal.Indexed256
			} else {
				color = terminal.TrueColor
			}
			message = "COLOR MODE CHANGED"
			writer.Invalidate()
		case 'p', 'P':
			world.Paused = !world.Paused
			if world.Paused {
				message = "SIMULATION PAUSED"
			} else {
				message = "SIMULATION RESUMED"
			}
		case 'r', 'R':
			*world = *sim.NewWorld()
			station=bridge.New()
   message = "SCENARIO RESET"
			lastArrival = -1
			writer.Invalidate()
		default:
			return false
		}
		dirty = true
		return false
	}
	for {
		select {
		case <-sigs:
			return nil
		case b, ok := <-input:
			if !ok {
				return nil
			}
			if event,ready:=parser.Feed(b);ready {
    if event.Mouse!=nil {
     if event.Mouse.Press&&event.Mouse.Button==0&&station.Seat==bridge.Navigation&&!station.PathMode&&station.Finalized&&event.Mouse.Y==h-5&&event.Mouse.X>=24&&event.Mouse.X<=35 {
      if world.Flight.Active {world.CancelFlight()} else if !world.Flight.Arrived&&world.SetFlightPlan(station.Route) {world.LaunchFlight()}
      dirty=true
     } else if station.Mouse(*event.Mouse,w,h,world.Snapshot()) {dirty=true;writer.Invalidate()}
    } else if handle(event.Key) {return nil}
   }
		case <-resizeTick.C:
			width, height, err := terminal.Size()
			if err == nil && (width != w || height != h) {
				w, h = width, height
				writer.Invalidate()
				dirty = true
				lastBytes = 0
			}
		case now := <-baseTick.C:
			elapsed := now.Sub(last).Seconds()
			last = now
			if elapsed < 0 {
				elapsed = 0
			}
			if elapsed > .25 {
				elapsed = .25
			}
			accumulator += elapsed
			steps := 0
			for accumulator >= 1.0/40 && steps < 10 {
				world.Step(1.0 / 40)
				accumulator -= 1.0 / 40
				steps++
			}
			if steps >= 10 {
				accumulator = 0
			}
			target := float64(fps)
			current := world.Snapshot()
			if len(current.Destinations)>0 {
				nav:=current.Navigation
				if nav.Arrival && lastArrival!=nav.Target {
					message="ARRIVED: "+current.Destinations[nav.Target].Name
					lastArrival=nav.Target
					dirty=true
				} else if !nav.Arrival && lastArrival==nav.Target {
					lastArrival=-1
				}
			}
			if current.Ship.Throttle == 0 && current.Ship.Velocity.Len() < .08 {
				target = math.Min(target, 4)
			}
			if current.Paused {
				target = 1
			}
			if dirty || now.Sub(lastDraw).Seconds() >= 1/target {
				draw(now)
			}
		}
	}
}
