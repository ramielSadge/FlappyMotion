package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type PhysicsBody struct {
	Pos rl.Vector2
	Vel rl.Vector2
}

func (pb *PhysicsBody) VelocityTick() {
	dt := rl.GetFrameTime()
	pb.Pos.X += pb.Vel.X * dt
	pb.Pos.Y += pb.Vel.Y * dt
}

type Player struct {
	Body   PhysicsBody
	Width  float32
	Height float32
}

func NewPlayer(x, y float32) Player {
	return Player{
		Body: PhysicsBody{
			Pos: rl.NewVector2(x, y),
			Vel: rl.NewVector2(0, 0),
		},
		Width:  50,
		Height: 50,
	}
}

type Pillar struct {
	X      float32
	Offset float32
	Color  rl.Color
	Scored bool
}

func NewPillar(x float32, color rl.Color) Pillar {
	return Pillar{
		X:      x,
		Offset: float32(rl.GetRandomValue(0, 500)),
		Color:  color,
		Scored: false,
	}
}

func loadHighScores(filename string) []int {
	scores := []int{0, 0, 0}
	data, err := os.ReadFile(filename)
	if err != nil {
		return scores
	}
	parts := strings.Split(strings.TrimSpace(string(data)), ",")
	for i := 0; i < 3 && i < len(parts); i++ {
		if n, err := strconv.Atoi(parts[i]); err == nil {
			scores[i] = n
		}
	}
	return scores
}

func saveHighScores(filename string, scores []int) {
	s := fmt.Sprintf("%d,%d,%d", scores[0], scores[1], scores[2])
	_ = os.WriteFile(filename, []byte(s), 0644)
}

func updateHighScores(score int, highScores []int) []int {
	if score > highScores[0] {
		highScores[2] = highScores[1]
		highScores[1] = highScores[0]
		highScores[0] = score
	} else if score > highScores[1] {
		highScores[2] = highScores[1]
		highScores[1] = score
	} else if score > highScores[2] {
		highScores[2] = score
	}
	return highScores
}

func main() {
	rl.InitWindow(1440, 900, "The game of all time: Adam is gamer GOD")
	defer rl.CloseWindow()
	rl.SetTargetFPS(120)

	const gravity float32 = 1700
	const jumpForce float32 = -650
	const maxFallSpeed float32 = 750
	const pillarSpeed float32 = 500
	const pillarWidth float32 = 150
	const pillarSpacing float32 = 500 * 1.15

	player := NewPlayer(300, 450)

	colors := []rl.Color{rl.Green, rl.Blue, rl.Purple, rl.Yellow, rl.Pink}

	numPillars := len(colors)
	pillars := make([]Pillar, numPillars)
	for i := 0; i < numPillars; i++ {
		pillars[i] = NewPillar(1600+float32(i)*pillarSpacing, colors[i])
	}

	score := 0
	highScores := loadHighScores("highscores.txt")
	gameOver := false

	for !rl.WindowShouldClose() {
		if gameOver && rl.IsKeyPressed(rl.KeyR) {
			highScores = updateHighScores(score, highScores)
			saveHighScores("highscores.txt", highScores)

			player = NewPlayer(300, 450)
			score = 0
			gameOver = false
			for i := 0; i < numPillars; i++ {
				pillars[i] = NewPillar(1600+float32(i)*pillarSpacing, colors[i])
			}
		}

		if !gameOver {
			dt := rl.GetFrameTime()
			player.Body.Vel.Y += gravity * dt
			if player.Body.Vel.Y > maxFallSpeed {
				player.Body.Vel.Y = maxFallSpeed
			}
			if rl.IsKeyPressed(rl.KeySpace) {
				player.Body.Vel.Y = jumpForce
			}
			player.Body.VelocityTick()

			if player.Body.Pos.Y < 0 {
				player.Body.Pos.Y = 0
				player.Body.Vel.Y = 0
			}
			if player.Body.Pos.Y > 900-player.Height {
				player.Body.Pos.Y = 900 - player.Height
				gameOver = true
				highScores = updateHighScores(score, highScores)
				saveHighScores("highscores.txt", highScores)
			}

			playerFront := player.Body.Pos.X + player.Width
			for i := range pillars {
				pillars[i].X -= pillarSpeed * dt

				if !pillars[i].Scored && pillars[i].X+pillarWidth < playerFront {
					score++
					pillars[i].Scored = true
				}

				if pillars[i].X+pillarWidth < 0 {
					maxX := float32(0)
					for _, p := range pillars {
						if p.X > maxX {
							maxX = p.X
						}
					}
					pillars[i].X = maxX + pillarSpacing
					pillars[i].Offset = float32(rl.GetRandomValue(0, 500))
					pillars[i].Scored = false
				}
			}

			playerRect := rl.NewRectangle(player.Body.Pos.X, player.Body.Pos.Y, player.Width, player.Height)
			for _, p := range pillars {
				pillarTop := rl.NewRectangle(p.X, -p.Offset, pillarWidth, 600)
				pillarBottom := rl.NewRectangle(p.X, 800-p.Offset, pillarWidth, 600)
				if rl.CheckCollisionRecs(playerRect, pillarTop) || rl.CheckCollisionRecs(playerRect, pillarBottom) {
					gameOver = true
					highScores = updateHighScores(score, highScores)
					saveHighScores("highscores.txt", highScores)
				}
			}
		}

		rl.BeginDrawing()
		if !gameOver {
			rl.ClearBackground(rl.Black)
		} else {
			rl.ClearBackground(rl.Red)
		}

		rl.DrawRectangle(int32(player.Body.Pos.X), int32(player.Body.Pos.Y), int32(player.Width), int32(player.Height), rl.Orange)

		for _, p := range pillars {
			rl.DrawRectangle(int32(p.X), int32(-p.Offset), int32(pillarWidth), 600, p.Color)
			rl.DrawRectangle(int32(p.X), int32(800-p.Offset), int32(pillarWidth), 600, p.Color)
		}

		rl.DrawText(fmt.Sprintf("Score: %d", score), 20, 20, 30, rl.White)

		if gameOver {

			gameOverText := "GAME OVER"
			gameOverTextWidth := rl.MeasureText(gameOverText, 60)
			rl.DrawText(gameOverText, (1440-int32(gameOverTextWidth))/2, 250, 60, rl.White)

			restartText := "Press R to Restart"
			restartTextWidth := rl.MeasureText(restartText, 30)
			rl.DrawText(restartText, (1440-int32(restartTextWidth))/2, 350, 30, rl.White)

			hsTitle := "High Scores"
			hsTitleWidth := rl.MeasureText(hsTitle, 40)
			rl.DrawText(hsTitle, (1440-int32(hsTitleWidth))/2, 420, 40, rl.White)

			for i := 0; i < 3; i++ {
				rankText := fmt.Sprintf("%d:", i+1)
				scoreText := fmt.Sprintf("%d", highScores[i])
				rankWidth := rl.MeasureText(rankText, 30)
				scoreWidth := rl.MeasureText(scoreText, 30)

				totalWidth := rankWidth + 10 + scoreWidth
				startX := (1440 - int32(totalWidth)) / 2

				rl.DrawText(rankText, startX, int32(470+40*i), 30, rl.White)
				rl.DrawText(scoreText, startX+rankWidth+10, int32(470+40*i), 30, rl.White)
			}
		}

		rl.EndDrawing()
	}
}
