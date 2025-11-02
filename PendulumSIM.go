package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type PendulumResults struct {
	Length  float64
	TetaMax float64
	Mass    float64
	G       float64
	T       float64
	Freq    float64
	Omega   float64
	VMax    float64
	AMax    float64
	ET      float64
	EKMax   float64
	EPMax   float64
	FTMax   float64
}

func PendulumSimulator(length, mass, tetamax, g float64) {
	radian := tetamax * math.Pi / 180

	// Basics part
	T := 2 * math.Pi * math.Sqrt(length/g) //period
	f := 1 / T                             //frequency
	omega := math.Sqrt(g / length)         //angular freq.

	// Motion part
	vm := omega * length * radian //max velocity
	am := g * radian              //max acceleration

	// Energy part
	ET := (mass * g * length) * (1 - math.Cos(radian)) //total energy
	EKm := ET
	EPm := ET
	// Both max kinetic energy and max potential energy is equal to E total, because the total energy is sum of two, and one's max is another's 0.

	// Force part
	FTm := (mass * g) + (mass*vm*vm)/length

	// Result part
	params := PendulumResults{
		Length:  length,
		TetaMax: tetamax,
		Mass:    mass,
		G:       g,
		T:       T,
		Freq:    f,
		Omega:   omega,
		VMax:    vm,
		AMax:    am,
		ET:      ET,
		EKMax:   EKm,
		EPMax:   EPm,
		FTMax:   FTm,
	}

	fmt.Print(params)
	VisualizePendulum(params)
}

func VisualizePendulum(p PendulumResults) {
	game := &pendulumGame{
		p:         p,
		t:         0,
		winWidth:  1400,
		winHeight: 800,
	}
	ebiten.SetWindowSize(game.winWidth, game.winHeight)
	ebiten.SetWindowTitle("Pendulum Simulation")
	if err := ebiten.RunGame(game); err != nil {
		panic(err)
	}
}

type pendulumGame struct {
	p         PendulumResults
	t         float64
	winWidth  int
	winHeight int
}

func (g *pendulumGame) Update() error {
	g.t += 1.0 / 60.0
	return nil
}

func (g *pendulumGame) Draw(screen *ebiten.Image) {
	// Draw gradient background
	g.drawGradientBackground(screen)

	// Calculate pendulum position
	cx, cy := float32(g.winWidth/2), float32(50)
	scale := float64(g.winHeight) * 0.6 / g.p.Length

	// Convert angle from degrees to radians and calculate position
	angle := g.p.TetaMax * math.Pi / 180.0 * math.Cos(g.p.Omega*10*g.t)
	x := cx + float32(g.p.Length*scale*math.Sin(angle))
	y := cy + float32(g.p.Length*scale*math.Cos(angle))

	// Draw pendulum components
	g.drawPendulum(screen, cx, cy, x, y)

	// Draw information panel
	g.drawInfoPanel(screen, y)

	// Draw real-time values
	g.drawRealTimeValues(screen, x, y, angle)
}

func (g *pendulumGame) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.winWidth, g.winHeight
}

func (g *pendulumGame) drawGradientBackground(screen *ebiten.Image) {
	// Light blue gradient
	for y := 0; y < g.winHeight; y++ {
		ratio := float64(y) / float64(g.winHeight)
		r := uint8(230 - 30*ratio)
		green := uint8(240 - 40*ratio)
		b := uint8(255 - 20*ratio)
		for x := 0; x < g.winWidth; x++ {
			screen.Set(x, y, color.RGBA{r, green, b, 255})
		}
	}
}

func (g *pendulumGame) drawPendulum(screen *ebiten.Image, cx, cy, x, y float32) {
	// Draw ceiling
	vector.StrokeLine(screen, cx-50, cy, cx+50, cy, 3, color.RGBA{100, 100, 100, 255}, true)

	// Draw pendulum string with shadow effect
	// Shadow
	vector.StrokeLine(screen, cx+2, cy+2, x+2, y+2, 3, color.RGBA{0, 0, 0, 100}, true)
	// Main string
	vector.StrokeLine(screen, cx, cy, x, y, 3, color.RGBA{50, 50, 50, 255}, true)

	// Calculate bob size based on mass (with reasonable limits)
	bobRadius := float32(math.Max(15, math.Min(40, g.p.Mass*10)))

	// Shadow
	vector.FillCircle(screen, x+3, y+3, bobRadius, color.RGBA{0, 0, 0, 80}, true)

	vector.FillCircle(screen, x, y, bobRadius, color.RGBA{139, 0, 0, 255}, true)

	// Bob border
	vector.StrokeCircle(screen, x, y, bobRadius, 2, color.RGBA{178, 34, 34, 255}, true)

	// Draw pivot point
	vector.FillCircle(screen, cx, cy, 8, color.RGBA{150, 75, 0, 255}, true)
	vector.StrokeCircle(screen, cx, cy, 8, 2, color.RGBA{100, 50, 0, 255}, true)
}

func (g *pendulumGame) drawInfoPanel(screen *ebiten.Image, bobY float32) {
	// Semi-transparent background for info panel
	panelWidth := 350
	panelHeight := 320
	panelX := g.winWidth - panelWidth - 20
	panelY := g.winHeight - panelHeight - 20

	// Draw panel background with border
	vector.FillRect(screen,
		float32(panelX), float32(panelY),
		float32(panelWidth), float32(panelHeight),
		color.RGBA{0, 0, 139, 255}, true)

	vector.StrokeRect(screen,
		float32(panelX), float32(panelY),
		float32(panelWidth), float32(panelHeight),
		2, color.RGBA{0, 0, 139, 255}, true)

	// Panel title
	ebitenutil.DebugPrintAt(screen, "PENDULUM PARAMETERS", panelX+10, panelY+10)

	// Draw parameter values
	startY := panelY + 40
	lineHeight := 20

	results := []struct {
		name  string
		value float64
		unit  string
	}{
		{"Length", g.p.Length, "m"},
		{"Mass", g.p.Mass, "kg"},
		{"Gravity", g.p.G, "m/s²"},
		{"Max Angle", g.p.TetaMax, "°"},
		{"Period", g.p.T, "s"},
		{"Frequency", g.p.Freq, "Hz"},
		{"Angular Frequency", g.p.Omega, "rad/s"},
		{"Max Velocity", g.p.VMax, "m/s"},
		{"Max Acceleration", g.p.AMax, "m/s²"},
		{"Total Energy", g.p.ET, "J"},
		{"Max Kinetic Energy", g.p.EKMax, "J"},
		{"Max Potential Energy", g.p.EPMax, "J"},
		{"Max Tension", g.p.FTMax, "N"},
	}

	for i, r := range results {
		text := fmt.Sprintf("%-25s: %8.3f %s", r.name, r.value, r.unit)
		ebitenutil.DebugPrintAt(screen, text, panelX+15, startY+i*lineHeight)
	}
}

func (g *pendulumGame) drawRealTimeValues(screen *ebiten.Image, x, y float32, angle float64) {
	// Calculate real-time physics values
	currentAngleDeg := angle * 180 / math.Pi
	currentVelocity := -g.p.TetaMax * math.Pi / 180.0 * g.p.Omega * math.Sin(g.p.Omega*g.t) * g.p.Length
	currentAcceleration := -g.p.TetaMax * math.Pi / 180.0 * g.p.Omega * g.p.Omega * math.Cos(g.p.Omega*g.t) * g.p.Length

	// Current energies
	currentKinetic := 0.5 * g.p.Mass * currentVelocity * currentVelocity
	currentPotential := g.p.Mass * g.p.G * g.p.Length * (1 - math.Cos(angle))

	infoX := 20
	infoY := g.winHeight - 140

	// Background for real-time values
	vector.FillRect(screen,
		float32(infoX-10), float32(infoY-10),
		350, 130,
		color.RGBA{0, 0, 139, 255}, true)

	vector.StrokeRect(screen,
		float32(infoX-10), float32(infoY-10),
		350, 130,
		2, color.RGBA{0, 0, 139, 255}, true)

	ebitenutil.DebugPrintAt(screen, "REAL-TIME VALUES:", infoX, infoY)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Current Angle: %8.2f°", currentAngleDeg), infoX, infoY+20)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Current Velocity: %7.3f m/s", currentVelocity), infoX, infoY+40)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Current Acceleration: %6.3f m/s²", currentAcceleration), infoX, infoY+60)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Kinetic Energy: %8.3f J", currentKinetic), infoX, infoY+80)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Potential Energy: %7.3f J", currentPotential), infoX, infoY+100)

}

func main() {

	// Start of the Input area
	var length float64
	var mass float64
	var tetamax float64
	var planet string

	fmt.Print("Enter the length of string in m: ")
	fmt.Scan(&length)
	fmt.Print("Enter the mass of object in kg: ")
	fmt.Scan(&mass)
	fmt.Print("Enter the max angle (teta_max)  in degrees: ")
	fmt.Scan(&tetamax)
	fmt.Print("Enter the planet this pendulum happens (e.g: Earth): ")
	fmt.Scan(&planet)
	// Finis of the Input area

	// Determining g depends on the given planet
	var g float64

	switch planet {
	case "Mercury":
		g = 3.70
	case "Venus":
		g = 8.87
	case "Earth":
		g = 9.81
	case "Mars":
		g = 3.71
	case "Jupiter":
		g = 24.79
	case "Saturn":
		g = 10.44
	case "Uranus":
		g = 8.69
	case "Neptune":
		g = 11.15
	case "Pluto":
		g = 0.62
	default:
		fmt.Println("Unknown planet, g is set as if pendulum is in Earth: 9.81")
		g = 9.81
	}

	PendulumSimulator(length, mass, tetamax, g)
}
