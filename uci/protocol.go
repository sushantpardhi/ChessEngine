package uci

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"basicEngine/attacks"
	"basicEngine/board"
	"basicEngine/movegen"
	"basicEngine/search"
)

type UCI struct {
	engine   *search.Engine
	position *board.Position
	debug    bool
}

func NewUCI() *UCI {
	return &UCI{
		engine:   search.NewEngine(),
		position: board.NewGame(),
		debug:    false,
	}
}

func (u *UCI) Run() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if u.debug {
			fmt.Fprintf(os.Stderr, ">> %s\n", line)
		}
		u.handleCommand(line)
	}
}

func (u *UCI) handleCommand(line string) {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return
	}

	cmd := parts[0]
	switch cmd {
	case "uci":
		u.cmdUCI()
	case "isready":
		fmt.Println("readyok")
	case "setoption":
		u.cmdSetOption(parts[1:])
	case "position":
		u.cmdPosition(parts[1:])
	case "go":
		u.cmdGo(parts[1:])
	case "quit":
		os.Exit(0)
	case "debug":
		if len(parts) > 1 && parts[1] == "on" {
			u.debug = true
		} else {
			u.debug = false
		}
	default:
		if u.debug {
			fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		}
	}
}

func (u *UCI) cmdUCI() {
	fmt.Println("id name ChessEngine")
	fmt.Println("id author Assistant")
	fmt.Println("option name Debug type check default false")
	fmt.Println("uciok")
}

func (u *UCI) cmdSetOption(args []string) {
	// Stub: implement custom engine options as needed
}

func (u *UCI) cmdPosition(args []string) {
	if len(args) == 0 {
		return
	}

	var pos *board.Position
	var err error

	if args[0] == "startpos" {
		pos = board.NewGame()
		args = args[1:]
	} else if args[0] == "fen" && len(args) > 1 {
		// Collect FEN from subsequent tokens until "moves"
		fenParts := []string{}
		i := 1
		for i < len(args) && args[i] != "moves" {
			fenParts = append(fenParts, args[i])
			i++
		}
		pos, err = board.ParseFEN(strings.Join(fenParts, " "))
		if err != nil {
			if u.debug {
				fmt.Fprintf(os.Stderr, "error parsing FEN: %v\n", err)
			}
			return
		}
		args = args[i:]
	} else {
		return
	}

	// Apply moves
	if len(args) > 0 && args[0] == "moves" {
		args = args[1:]
		for _, moveStr := range args {
			moves := movegen.GenerateLegalMoves(pos, attacks.Color(pos.SideToMove))
			found := false
			for i := 0; i < moves.Count; i++ {
				move := moves.Moves[i]
				from := move.From()
				to := move.To()
				if algebraicToMove(moveStr) == algebraicFromMove(from, to) {
					state := movegen.MakeMove(pos, move)
					_ = state
					found = true
					break
				}
			}
			if !found && u.debug {
				fmt.Fprintf(os.Stderr, "illegal move: %s\n", moveStr)
			}
		}
	}

	u.position = pos
}

func (u *UCI) cmdGo(args []string) {
	depth := 6
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "depth":
			if i+1 < len(args) {
				if d, err := strconv.Atoi(args[i+1]); err == nil {
					depth = d
				}
				i++
			}
		case "movetime":
			// Parse but ignore for now (no time management yet)
			if i+1 < len(args) {
				i++
			}
		case "wtime":
			if i+1 < len(args) {
				i++
			}
		case "btime":
			if i+1 < len(args) {
				i++
			}
		}
	}

	// Define info callback to output UCI info commands
	infoCallback := func(d, nodes int64, score int, nps int64, pv []movegen.Move) {
		pvStr := ""
		for _, m := range pv {
			pvStr += moveToAlgebraic(m) + " "
		}
		fmt.Printf("info depth %d nodes %d score cp %d nps %d pv %s\n", d, nodes, score, nps, pvStr)
	}

	result := u.engine.SearchWithCallback(u.position, depth, infoCallback)
	moveStr := moveToAlgebraic(result.BestMove)
	fmt.Printf("bestmove %s\n", moveStr)
}

func algebraicToMove(s string) string {
	if len(s) >= 4 {
		return s[:4]
	}
	return s
}

func algebraicFromMove(from, to int) string {
	fromFile := byte('a' + (from % 8))
	fromRank := byte('1' + (from / 8))
	toFile := byte('a' + (to % 8))
	toRank := byte('1' + (to / 8))
	return string([]byte{fromFile, fromRank, toFile, toRank})
}

func moveToAlgebraic(m movegen.Move) string {
	if m == 0 {
		return "0000"
	}
	from := m.From()
	to := m.To()
	fromFile := byte('a' + (from % 8))
	fromRank := byte('1' + (from / 8))
	toFile := byte('a' + (to % 8))
	toRank := byte('1' + (to / 8))
	return string([]byte{fromFile, fromRank, toFile, toRank})
}
