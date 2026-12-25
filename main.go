package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

const N, S, E, W = -10, 10, 1, -1
const A8, H8, A1, H1 = 21, 28, 91, 98
const E8, E1 = 25, 95
const PIECE = " .pPnNbBrRqQkK"
const RANK = "  87654321  "
const FILE = " abcdefgh "

var ADVANCES = [...]int{S, N}

func BOOL(b bool) int { // golang for reasons unknown to me has no native way to convert a boolean to an integer
	if b {
		return 1
	}
	return 0
}

var e_BishopPair = 11
var e_material = []int{0, 90, 383, 419, 665, 1338, 0}
var e_tempo = 15
var e_passerKing = 8
var e_passerRank = []int{0, 4, 3, 15, 50, 132, 215, 0}
var e_phalanx = []int{7, 13}

var e_egKingFile = []int{0, -55, -29, -13, -1, -9, -3, -33, -57, 0} //B
var e_egKingRank = []int{13, 47, 54, 54, 59, 52, 42, 2}             //B

var e_mobility = []int{0, 43, 37, 24, 23, 13, -25}

var e_altmaterial = []int{0, -50, 4, 15, -6, -2, 0}
var e_shield = []int{0, 102, 100, 29, 24, 24, 13, 47, 26, 0}    //A
var e_shieldbase = []int{0, -34, 24, 18, 14, 17, 31, 45, 5, 0}  //A
var e_mgKingFile = []int{0, 17, 22, 39, 0, 74, 33, 115, 134, 0} //B
var e_mgKingRank = []int{135, 102, 165, 24, -95, -85, -49, -1}  //B
var e_pawnattacked = 97

var e_risk = []int{2374, 838, 370, 167, 84, -57, -177, -248, -167}
var phaseWeights = [14]int{0, -1, 7, 33, 50, 169, 31} //F 3 LOC

var e_table = [64]int{ // 20+ LOC
	320, -674, 370, 495, 821, 905, 1191, 2237,
	179, 414, 745, 560, 1097, 817, 1878, 1153,
	473, 818, 855, 456, 1904, 1958, 2247, 772,
	636, 608, 480, 1076, 1014, 1141, 737, 1197,
	530, 325, 710, 992, 1059, 678, 380, 405,
	-71, 432, 646, 645, 698, 710, 930, 105,
	-199, 389, 569, 502, 467, 904, 560, 7,
	158, 296, 474, 219, 431, 784, 412, -485}

var weight_table = [2][4][120]int{}

const e_divider = 1000

var e_contempt = 0

var Zobrist [16][120]uint64
var nodes int = 0
var spent [100][100]int

const MAX_HISTORY = 256

var residual [2][16384]int16
var extraError [2][1792]int16
var evals [256]int

type Board struct {
	squares      [120]int8
	pieceCount   [16]int8
	kings        [2]int
	enpassant    int
	zobrist      uint64
	recent       [2]Move
	context      [4]uint16
	mobilities   [2]int
	castleRights [2][2]bool
	sidetomove   int8
	inCheck      bool
	ply          int
}

type Move struct {
	start int8
	end   int8
}

func (move Move) stringify(board *Board) string {
	if board != nil && (board.squares[move.start]/2) == 1 && (move.end < A8+S || move.end > H1+N) {
		return string(FILE[move.start%10]) + string(RANK[move.start/10]) + string(FILE[move.end%10]) + string(RANK[move.end/10]) + "q"
	}
	return string(FILE[move.start%10]) + string(RANK[move.start/10]) + string(FILE[move.end%10]) + string(RANK[move.end/10])
}

func Parse(sqstr string) int {
	return strings.Index(FILE, sqstr[0:1]) + strings.Index(RANK, sqstr[1:2])*10
}

func FromFen(fen string) Board {
	board := Board{}
	fenparts := strings.Split(fen, " ")

	// TODO: for morning I had this crazy idea, what if we just spam replaces to create the board via string and then convert it all in one loop
	// wicked
	nextStop := A8
	for i := range 120 {
		board.Edit(i, int8(BOOL(i%10 == 0 || i%10 == 9 || i < A8 || i > H1)))
		if i == nextStop && nextStop <= H1 {
			char := fenparts[0][0:1]
			fenparts[0] = fenparts[0][1:]
			piece := int8(strings.Index(PIECE, char))
			nextStop += 1

			if piece >= 0 {
				board.Edit(i, piece)
				if piece >= 12 {
					board.kings[piece&1] = i
				}
			} else if char == "/" {
				nextStop += 1
			} else {
				nextStop += 9 - strings.Index(RANK, char)
			}
		}
	}

	board.sidetomove = int8(BOOL(fenparts[1] == "w"))

	board.castleRights[0][0] = strings.Index(fenparts[2], "q") > -1
	board.castleRights[0][1] = strings.Index(fenparts[2], "k") > -1
	board.castleRights[1][0] = strings.Index(fenparts[2], "Q") > -1
	board.castleRights[1][1] = strings.Index(fenparts[2], "K") > -1

	if fenparts[3] != "-" {
		board.enpassant = Parse(fenparts[3])
	}

	return board
}

func (board *Board) Edit(index int, newpiece int8) {
	oldpiece := board.squares[index]
	board.zobrist ^= Zobrist[oldpiece][index] ^ Zobrist[newpiece][index]
	board.pieceCount[oldpiece] -= 1
	board.pieceCount[newpiece] += 1
	board.squares[index] = newpiece
}

var patterns = [7][]int{
	2: {N + N + W, N + N + E, S + S + W, S + S + E, E + E + N, E + E + S, W + W + N, W + W + S},
	{N + W, N + E, S + W, S + E},
	{N, S, E, W},
	{N, S, E, W, N + W, N + E, S + W, S + E},
	{N, S, E, W, N + W, N + E, S + W, S + E},
}

func (board *Board) PawnDefends(sq int, attacker int8) int {
	return BOOL(board.squares[sq+W-ADVANCES[attacker]] == 2+attacker) + BOOL(board.squares[sq+E-ADVANCES[attacker]] == 2+attacker)
}

func (board *Board) Generate(capturesOnly bool) ([]Move, int) {
	return board.generate(capturesOnly, make([]Move, 0, 64))
}

func (board *Board) generate(capturesOnly bool, moves []Move) ([]Move, int) {
	attention := &weight_table[board.sidetomove][(board.kings[1-board.sidetomove]%10-1)/2]

	advance := ADVANCES[board.sidetomove]
	dynamicMobility := 0
	pawnIndexes := make([]int8, 0, 16)
	var whiterear [10]int
	blackrear := [10]int{7, 7, 7, 7, 7, 7, 7, 7, 7, 7}

	for i := A8; i <= H1; i++ {
		piece := board.squares[i]
		if piece < 2 {
			continue
		}

		piecetype := piece / 2

		if piecetype == 1 {
			pawnIndexes = append(pawnIndexes, int8(i))
			if piece&1 == 1 {
				whiterear[i%10] = max(whiterear[i%10], i/10-2)
			} else {
				blackrear[i%10] = min(blackrear[i%10], i/10-2)
			}
		}

		if piece&1 != board.sidetomove {
			continue
		}

		mobValue := attention[i]
		if piecetype == 1 {
			if (!capturesOnly || i+advance < A8+S || i+advance > H1+N) && board.squares[i+advance] == 0 {
				moves = append(moves, Move{int8(i), int8(i + advance)})
				if ((board.sidetomove == 1 && A1+N <= i) || (board.sidetomove == 0 && i <= H8+S)) && board.squares[i+advance+advance] == 0 {
					moves = append(moves, Move{int8(i), int8(i + advance + advance)})
				}
			}

			for _, pawnCapture := range []int{i + advance + W, i + advance + E} {
				victim := board.squares[pawnCapture]
				if victim > 1 && (victim&1 != piece&1) {
					moves = append(moves, Move{int8(i), int8(pawnCapture)})
					dynamicMobility += e_pawnattacked * e_divider * BOOL(victim > 3)
				}
			}
		} else {
			ray := (piecetype / 3) == 1
			for _, dir := range patterns[piecetype] {
				for end := i + dir; ; end += dir {
					victim := board.squares[end]

					if victim == 0 || (victim > 1 && victim&1 != piece&1) {
						if board.PawnDefends(end, 1-board.sidetomove) == 0 {
							mobValue += attention[end]
						}

						if !capturesOnly || victim != 0 {
							moves = append(moves, Move{int8(i), int8(end)})
						}
					}

					if victim != 0 || !ray {
						break
					}
				}
			}
		}
		dynamicMobility += (e_mobility[piecetype] * mobValue)
	}

	if board.enpassant != 0 {
		for _, enpassantStart := range []int{board.enpassant - advance + W, board.enpassant - advance + E} {
			if board.squares[enpassantStart] == 2+board.sidetomove {
				moves = append(moves, Move{int8(enpassantStart), int8(board.enpassant)})
			}
		}
	}

	// TODO: we could save a lot of time if we moved the incheck inside of the capturesOnly clause since we dont yet use it in eval, and its worthless in qsearch
	kingIndex := board.kings[board.sidetomove]
	board.inCheck = board.attacked(kingIndex, 1-board.sidetomove)
	if !capturesOnly && (kingIndex == E8 || kingIndex == E1) && !board.inCheck {
		if board.castleRights[board.sidetomove][1] && board.squares[kingIndex+E+E] == 0 && board.squares[kingIndex+E] == 0 {
			moves = append(moves, Move{int8(kingIndex), int8(kingIndex + E + E)})
		}
		if board.castleRights[board.sidetomove][0] && board.squares[kingIndex+W+W+W] == 0 && board.squares[kingIndex+W+W] == 0 && board.squares[kingIndex+W] == 0 {
			moves = append(moves, Move{int8(kingIndex), int8(kingIndex + W + W)})
		}
	}

	board.mobilities[board.sidetomove] = dynamicMobility / e_divider
	score, dynamic_score, dynamics_weight := 0, board.mobilities[1]-board.mobilities[0], 0
	dynamic_score += (e_contempt * BOOL((board.ply-int(board.sidetomove))%2 == 1)) - (e_contempt * BOOL((board.ply-int(board.sidetomove))%2 == 0))

	for piecetype := range 7 {
		score += e_material[piecetype] * int((board.pieceCount[piecetype*2+1] - board.pieceCount[piecetype*2]))
		dynamic_score += e_altmaterial[piecetype] * int((board.pieceCount[piecetype*2+1] - board.pieceCount[piecetype*2]))
		dynamics_weight += phaseWeights[piecetype] * int((board.pieceCount[piecetype*2+1] + board.pieceCount[piecetype*2]))
	}

	score += e_BishopPair * (BOOL(board.pieceCount[7] >= 2) - BOOL(board.pieceCount[6] >= 2))
	wkingfile, bkingfile := board.kings[1]%10, board.kings[0]%10
	score += e_egKingFile[wkingfile] + e_egKingRank[board.kings[1]/10-2]
	score -= e_egKingFile[bkingfile] + e_egKingRank[7-(board.kings[0]/10-2)]
	dynamic_score += e_mgKingFile[wkingfile] + e_mgKingRank[board.kings[1]/10-2]
	dynamic_score -= e_mgKingFile[bkingfile] + e_mgKingRank[7-(board.kings[0]/10-2)]

	for i := -1; i <= 1; i++ {
		dynamic_score += e_shieldbase[wkingfile+i] * BOOL(whiterear[wkingfile+i] == 6 || board.squares[board.kings[1]+N+i] == 7)
		dynamic_score += e_shield[wkingfile+i] * BOOL(whiterear[wkingfile+i] != 0)
		dynamic_score -= e_shieldbase[bkingfile+i] * BOOL(blackrear[bkingfile+i] == 1 || board.squares[board.kings[0]+S+i] == 6)
		dynamic_score -= e_shield[bkingfile+i] * BOOL(blackrear[bkingfile+i] != 7)
	}

	var whitepasser [10]int
	var blackpasser [10]int

	// Weak pawn evaluation
	for _, sq := range pawnIndexes {
		piece := board.squares[sq]
		pfile := int(sq) % 10
		prank := int(sq)/10 - 2

		if piece&1 == 1 {
			if blackrear[pfile-1] >= prank && blackrear[pfile] >= prank && blackrear[pfile+1] >= prank {
				whitepasser[pfile] = max(whitepasser[pfile], 7-prank)
			}

			score += e_phalanx[BOOL(blackrear[pfile] == 7)] * (BOOL(piece == board.squares[sq+W]) + BOOL(piece == board.squares[sq+E]) + 2*board.PawnDefends(int(sq), 1))
		} else {
			if whiterear[pfile-1] <= prank && whiterear[pfile] <= prank && whiterear[pfile+1] <= prank {
				blackpasser[pfile] = max(blackpasser[pfile], prank)
			}

			score -= e_phalanx[BOOL(whiterear[pfile] == 0)] * (BOOL(piece == board.squares[sq+W]) + BOOL(piece == board.squares[sq+E]) + 2*board.PawnDefends(int(sq), 0))
		}
	}

	// Passer evaluation
	for file := range 10 {
		score += e_passerRank[whitepasser[file]] - e_passerRank[blackpasser[file]]
		score += board.passerKing(file, whitepasser[file], 1) - board.passerKing(file, blackpasser[file], 0)
	}

	final_score := score + (dynamic_score*max(0, dynamics_weight))/e_divider

	drawishness_weight := e_risk[board.pieceCount[2+BOOL(final_score >= 0)]] // TODO: we can just inline this line lol
	final_score = (final_score * e_divider) / (e_divider + dynamics_weight + drawishness_weight)
	if board.sidetomove == 0 {
		final_score = -final_score
	}
	return moves, final_score + e_tempo
}

func kingDistance(a, b int) int {
	dx, dy := a%10-b%10, a/10-b/10
	return max(dx, -dx, dy, -dy)
}

func (board *Board) passerKing(file, rank, side int) int {
	if rank < 3 { // Only fourth-rank and more advanced passers; rank is zero-based.
		return 0
	}
	rankFromTop := [2]int{rank, 7 - rank}[side]
	square := (rankFromTop+2)*10 + file
	return e_passerKing * (rank - 2) * (kingDistance(square, board.kings[1-side]) - kingDistance(square, board.kings[side]))
}

func (board *Board) attacked(start int, attacker int8) bool {
	if board.PawnDefends(start, attacker) > 0 {
		return true
	}

	for i, dir := range []int{N, S, E, W, N + W, N + E, S + E, S + W} {
		sq := start + dir
		for board.squares[sq] == 0 {
			sq += dir
		}
		piece := board.squares[sq]
		adjacentKing := sq == start+dir && piece == 12+attacker
		if adjacentKing || (i < 4 && (piece == 10+attacker || piece == 8+attacker)) || (i >= 4 && (piece == 10+attacker || piece == 6+attacker)) {
			return true
		}
	}

	return slices.ContainsFunc(patterns[2], func(dir int) bool { return board.squares[start+dir] == 4+attacker })
}

func (board *Board) pawnRecaptures(target int8) bool {
	for _, offset := range []int{W, E} {
		from := int(target) - ADVANCES[board.sidetomove] + offset
		if board.squares[from] == 2+board.sidetomove && board.Apply(Move{int8(from), target}) != nil {
			return true
		}
	}
	return false
}

func (board *Board) Apply(move Move) *Board {
	next := new(Board)
	if !board.play(move, next) {
		return nil
	}
	return next
}

func (board *Board) play(move Move, copyBoard *Board) bool {
	*copyBoard = *board
	copyBoard.recent = [2]Move{move, board.recent[0]}
	copyBoard.context = [4]uint16{uint16(board.squares[move.start]-1)*100 + uint16(move.end), board.context[0], board.context[1], board.context[2]}

	newEP := 0

	if move.start != move.end {
		movingPiece := copyBoard.squares[move.start]
		copyBoard.Edit(int(move.start), 0)
		copyBoard.Edit(int(move.end), movingPiece)

		advance := ADVANCES[copyBoard.sidetomove]

		if movingPiece <= 3 {
			// Enpassant capture -> remove extra pawn
			if int(move.end) == copyBoard.enpassant {
				copyBoard.Edit(int(move.end)-advance, 0)
			}

			// Double push -> set enpassant square
			if int(move.end-move.start) == advance+advance {
				newEP = int(move.start) + advance
			}

			// Promotion -> turn it into a queen
			if move.end < A8+S || move.end > H1+N {
				copyBoard.Edit(int(move.end), 10+copyBoard.sidetomove)
			}
		} else if movingPiece >= 12 {
			// Update kingpos
			copyBoard.kings[copyBoard.sidetomove] = int(move.end)

			// Castle -> move rook, do some validation
			if distance := int(move.end - move.start); distance == -2 || distance == 2 {
				transit := int(move.start) + distance/2
				if copyBoard.attacked(transit, 1-copyBoard.sidetomove) {
					return false
				}
				rookOffset := [2]int{2 * W, E}[BOOL(distance > 0)]
				corner := int(move.end) + rookOffset
				copyBoard.Edit(corner, 0)
				copyBoard.Edit(transit, 8+copyBoard.sidetomove)
			}

			// Invalidate castling
			copyBoard.castleRights[copyBoard.sidetomove] = [2]bool{}
		}

		for i, corner := range [4]int8{A8, H8, A1, H1} {
			copyBoard.castleRights[i/2][i%2] = copyBoard.castleRights[i/2][i%2] && move.start != corner && move.end != corner
		}
	}

	if copyBoard.attacked(copyBoard.kings[copyBoard.sidetomove], 1-copyBoard.sidetomove) {
		return false
	}

	copyBoard.sidetomove = 1 - copyBoard.sidetomove
	copyBoard.enpassant = newEP
	copyBoard.inCheck = false
	copyBoard.ply += 1

	return true
}

func (board *Board) print() {
	for i, piece := range board.squares {
		fmt.Print(string(PIECE[piece]))
		if i%10 == 9 {
			fmt.Println("")
		}
	}
	fmt.Println(board.zobrist)
}

func (board *Board) Hash() uint64 {
	return board.zobrist ^ Zobrist[15][board.enpassant] ^ Zobrist[15][board.sidetomove] ^ Zobrist[15][2+BOOL(board.castleRights[0][0])] ^ Zobrist[15][4+BOOL(board.castleRights[0][1])] ^ Zobrist[15][6+BOOL(board.castleRights[1][0])] ^ Zobrist[15][8+BOOL(board.castleRights[1][1])]
}

func findAfter(word string, strlist []string) []string {
	for i, v := range strlist {
		if v == word {
			return strlist[i+1:]
		}
	}
	return []string{}
}

type entry struct {
	key   uint64
	move  Move
	score int16
	depth int8
	bound int8
}

const hashsize = 1 << 20

var table [hashsize]entry

var history [2][14][128]int
var reply [1300][14][128]int

func (board *Board) quietPromotion(move Move) bool {
	return board.squares[move.start]/2 == 1 && board.squares[move.end] == 0 && (move.end < A8+S || move.end > H1+N)
}

func alphabeta(board *Board, alpha, beta, depth int, nullallowed bool, skip ...Move) int {
	pv, verifying := beta-alpha != 1, len(skip) != 0
	nodes += 1
	bestScore := -9999

	hash := board.Hash()
	tt := table[hash%hashsize]

	if board.ply != 0 && depth > 0 && slices.Contains(repetition, hash) {
		return 0
	}

	if !verifying && !pv && tt.key == hash && (int(tt.depth) >= depth || 0 >= depth) {
		if score := int(tt.score); tt.bound == 0 || tt.bound == 1 && score <= alpha || tt.bound == -1 && score >= beta {
			return score
		}
	}

	if depth == 0 && board.ply < 24 && board.attacked(board.kings[board.sidetomove], 1-board.sidetomove) {
		depth, nullallowed = 1, false
	}
	var moveBuffer [256]Move
	moves, staticEval := board.generate(depth <= 0, moveBuffer[:0])
	rawEval := staticEval
	cell := &residual[board.sidetomove][(uint64(board.recent[0].start)*127+uint64(board.recent[0].end)+uint64(board.recent[1].end)*31)%16384]
	last := board.recent[0].end
	extra := &extraError[board.sidetomove][int(board.squares[last])*128+int(last)]
	staticEval += int(*cell)/32 + int(*extra)/116
	evals[board.ply] = staticEval

	improving := board.ply > 1 && staticEval > evals[board.ply-2]
	// Remove both tempo bonuses when comparing opposite-side evaluations.
	opponentWorsening := board.ply > 0 && nullallowed && staticEval+evals[board.ply-1] > 2*e_tempo

	// Preserve fail-low moves: Simbelmyne PR217 (Sam Roelants, GPL-3.0).
	bestMove, extension := Move{}, 0
	if !verifying && tt.key == hash {
		staticEval, bestMove = int(tt.score), tt.move
	}
	if !verifying && depth > 3 && (tt.key != hash || board.ply > 0 && bestMove.start == bestMove.end) {
		depth--
	}

	// standpat
	if depth <= 0 {
		bestScore, alpha = staticEval, max(alpha, staticEval)
		if bestScore >= beta {
			return bestScore
		}
	} else if board.inCheck && nullallowed {
		depth++
	}

	if !verifying && depth > 0 && !pv && !board.inCheck {
		// Reverse futility pruning RFP
		if staticEval-((20*depth*depth)+50-32*depth*BOOL(opponentWorsening)) > beta {
			return staticEval
		}

		// Null move pruning NMP
		if staticEval >= beta && nullallowed && depth >= 3 && (0 < board.pieceCount[4+board.sidetomove]+board.pieceCount[6+board.sidetomove]+board.pieceCount[8+board.sidetomove]+board.pieceCount[10+board.sidetomove]) {
			var nullBoard Board
			board.play(Move{}, &nullBoard)
			if -alphabeta(&nullBoard, -beta, -alpha, ((depth-4)-(depth/5))-((staticEval-beta)/200), false) >= beta {
				return beta
			}
		}
	}

	if depth >= 6 && board.ply > 0 && board.ply < min(24, 2*depth) && bestMove.start != 0 &&
		tt.bound <= 0 && int(tt.depth) >= depth-3 && -9000+depth < staticEval && staticEval < 9000 {
		cut := staticEval - depth
		rival := alphabeta(board, cut-1, cut, (depth-1)/2, false, bestMove)
		if rival >= cut && cut >= beta && beta > -9000 {
			return cut
		}
		extension = BOOL(rival < cut) + BOOL(!pv && rival < cut-13) + BOOL(!pv && board.squares[bestMove.end] == 0 && rival < cut-40)
	}
	repetition = append(repetition, hash)

	var priorities [256]int
	one, two, four := &reply[board.context[0]], &reply[board.context[1]], &reply[board.context[3]]
	for i, move := range moves {
		p, to, victim := board.squares[move.start], move.end, board.squares[move.end]
		priorities[i] = int(victim)*1_000_000 + history[BOOL(victim == 0)][p][to] + BOOL(victim == 0)*(2*(one[p][to]+two[p][to])+four[p][to])
		if tt.move.end == move.end && tt.move.start == move.start {
			priorities[i] = 1_000_000_000 * (1 - 2*BOOL(verifying)) // Keep the excluded move out of history penalties.
		}
		if depth <= 0 && board.quietPromotion(move) {
			priorities[i] = 1_000_000_001 // Search new quiet promotions before delta can stop captures.
		}
	}

	quietsLeft := ((1 + depth*depth) >> BOOL(!improving)) + 1

	legals := 0
	var boundtype int8 = 1
	var nextBoard Board

	for i := range moves {
		// Selection sort
		remaining := priorities[i:len(moves)]
		besti := i + slices.Index(remaining, slices.Max(remaining))

		nextMove := moves[besti]
		quietPromotion := depth <= 0 && board.quietPromotion(nextMove)

		priorities[i], priorities[besti] = priorities[besti], priorities[i]
		moves[i], moves[besti] = moves[besti], moves[i]

		if depth <= 0 && !pv && !board.inCheck && !quietPromotion &&
			staticEval+e_material[board.squares[nextMove.end]/2]+25 < alpha { // Delta pruning
			break
		}

		if board.ply > 0 && bestScore > -9000 && board.squares[nextMove.end] == 0 && !quietPromotion {
			if quietsLeft <= 0 {
				break
			}
			quietsLeft -= 1
		}

		if verifying && nextMove == skip[0] || !board.play(nextMove, &nextBoard) {
			continue
		}

		// A legal pawn reply still wins material even if its pawn is recaptured.
		if depth <= 0 && !pv && !board.inCheck && board.squares[nextMove.end] > 1 &&
			e_material[board.squares[nextMove.start]/2] > e_material[board.squares[nextMove.end]/2]+e_material[1] &&
			nextMove.end >= A8+S && nextMove.end <= H1+N &&
			!nextBoard.attacked(nextBoard.kings[nextBoard.sidetomove], board.sidetomove) && nextBoard.pawnRecaptures(nextMove.end) {
			continue
		}

		// Skip unpromising quiet piece moves, preserving checks and pawn moves.
		if board.ply > 0 && !board.inCheck && depth > 0 && depth < 10 && bestScore > -9000 &&
			board.squares[nextMove.end] == 0 && !board.quietPromotion(nextMove) && int(nextMove.end) != board.enpassant &&
			evals[board.ply]+112*depth+history[1][board.squares[nextMove.start]][nextMove.end]*2+100 < alpha {
			continue
		}

		legals += 1

		before := nodes
		score, searchDepth := 0, depth-1+extension*BOOL(nextMove == tt.move)
		if legals == 1 || depth <= 0 {
			if quietPromotion && nextBoard.attacked(nextBoard.kings[nextBoard.sidetomove], board.sidetomove) {
				searchDepth = 1 // A checking promotion needs all legal replies, including quiet evasions.
			}
			score = -alphabeta(&nextBoard, -beta, -alpha, searchDepth, true)
		} else {
			reduction := (depth + legals) / 16
			reduction += -history[BOOL(board.squares[nextMove.end] == 0)][board.squares[nextMove.start]][nextMove.end] / 64 // default 64
			reduction = max(min(reduction, 1+depth/3), 0)                                                                   // 1 + depth/3 gained like 2 elo

			score = -alphabeta(&nextBoard, -alpha-1, -alpha, depth-1-reduction, true)
			if score > alpha && reduction > 0 {
				score = -alphabeta(&nextBoard, -alpha-1, -alpha, depth-1, true)
			}

			if score > alpha && pv {
				score = -alphabeta(&nextBoard, -beta, -alpha, depth-1, true)
			}
		}

		if board.ply == 0 {
			spent[nextMove.start][nextMove.end] += nodes - before
		}
		bestScore = max(bestScore, score)

		if score > alpha {
			bestMove, alpha, boundtype = nextMove, score, 0
		}

		if score >= beta {
			boundtype = -1
			bonus := min(depth*depth, MAX_HISTORY)
			rows := [2][]*[14][128]int{{&history[0]}, {&history[1], one, two, four}}
			for j, m := range moves[:i+1] {
				for _, row := range rows[BOOL(board.squares[m.end] == 0)] {
					h := &row[board.squares[m.start]][m.end]
					*h += BOOL(row != &reply[0]) * ((2*BOOL(j == i)-1)*bonus - bonus*(*h)/MAX_HISTORY)
				}
			}
			break
		}
	}

	repetition = repetition[:len(repetition)-1]

	if !verifying && legals == 0 && depth > 0 && !board.inCheck {
		return 0
	}

	if !verifying && depth > 0 && !board.inCheck && bestScore > -8000 && bestScore < 8000 && (bestMove == (Move{}) || board.squares[bestMove.end] == 0) && (boundtype == 0 || boundtype == 1 && bestScore < rawEval || boundtype == -1 && bestScore > rawEval) {
		target := max(-3072, min(3072, (bestScore-rawEval)*32))
		*cell += int16((target - int(*cell)) * min(depth, 12) / 64)
		errorCP := max(-81, min(81, bestScore-evals[board.ply]))
		*extra += int16((errorCP*280 - int(*extra)) * min(depth*depth+2, 62) / 596)
	}
	bestScore += BOOL(bestScore < -9000) // Mate distance/delay adjustment

	if !verifying && (board.ply == 0 || hash == tt.key || depth > int(tt.depth) || 3/float64(max(1, 1+2*int(tt.depth)-depth)) > rand.Float64()) { // TODO: reduce
		table[hash%hashsize] = entry{hash, bestMove, int16(bestScore), int8(depth), boundtype}
	}

	return bestScore
}

var uciBoard Board
var repetition []uint64 = []uint64{}
var openingBook = map[uint64][]string{}

func printpv(maxdepth int) string {
	pvstr := ""
	board := &uciBoard
	for i := 0; i < maxdepth+4 && board != nil; i++ {
		key := board.Hash()
		hint := table[key%hashsize]
		m := hint.move
		if hint.key != key || m.end == m.start {
			break
		}

		pvstr += m.stringify(board) + " "
		board = board.Apply(m)
	}
	return strings.TrimSpace(pvstr)
}

func main() {
	fmt.Println("info string Started")
	for i := range 15 {
		for j := range 120 {
			Zobrist[i+1][j] = rand.Uint64()
		}
	}

	for a := range e_table {
		mailbox_index := ((a>>3 + 2) * 10) + (a & 7) + 1
		for b := range 4 {
			weight_table[1][b][mailbox_index] = (b*e_table[a] + (3-b)*e_table[a^7]) / 3
			weight_table[0][b][mailbox_index] = (b*e_table[a^56] + (3-b)*e_table[a^56^7]) / 3
		}
	}

	file, err := os.Open("book.txt")
	if err == nil {
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			text := strings.TrimSpace(string(scanner.Text()))
			fmt.Println("info string", text)
			if len(text) > 2 && (string(text[0:2]) == "w " || string(text[0:2]) == "b ") {
				bookBoard := FromFen("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
				for i, movestr := range strings.Fields(text)[1:] {
					if i%2 == BOOL(string(text[0]) == "b") {
						openingBook[bookBoard.Hash()] = append(openingBook[bookBoard.Hash()], movestr) // Isnt it beautiful that golangs datastructure are useful even with zero values *chefs kiss*
					}
					bookBoard = *bookBoard.Apply(Move{int8(Parse(movestr[0:2])), int8(Parse(movestr[2:4]))})
				}
			}
		}
	}
	file.Close()

	uciBoard = FromFen("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	reader := bufio.NewReader(os.Stdin)

	for {
		line, _ := reader.ReadString('\n')
		args := strings.Fields(strings.Replace(line, "startpos", "fen rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", 1))

		if len(args) != 0 {
			switch string(args[0]) {
			case "uci":
				fmt.Println("id name Tabby\nid author ffloof\nuciok")
			case "isready":
				fmt.Println("readyok")
			case "ucinewgame":
				clear(history[:])
				clear(reply[:])
				clear(residual[:])
				clear(extraError[:])
			case "print":
				uciBoard.print()
				uciBoard.sidetomove = 1 - uciBoard.sidetomove
				uciBoard.Generate(true)
				uciBoard.sidetomove = 1 - uciBoard.sidetomove
				_, e := uciBoard.Generate(true)
				fmt.Println("eval", e, "\n")
			case "position":
				uciBoard = FromFen(strings.Join(findAfter("fen", args)[0:4], " "))
				repetition = nil
				for _, movestr := range findAfter("moves", args) {
					move := Move{int8(Parse(movestr[0:2])), int8(Parse(movestr[2:4]))}
					repetition = append(repetition, uciBoard.Hash())
					if uciBoard.squares[move.start] <= 3 || uciBoard.squares[move.end] != 0 {
						repetition = nil // Positions before a pawn move or capture cannot recur.
					}
					uciBoard = *uciBoard.Apply(move)
				}
				uciBoard.ply = 0
			case "go":
				bookmoves, inbook := openingBook[uciBoard.Hash()]
				if inbook {
					fmt.Println("bestmove", bookmoves[rand.Intn(len(bookmoves))])
					continue
				}

				timeAlloc := 1000
				if len(findAfter("movetime", args)) != 0 {
					timeAlloc, _ = strconv.Atoi(findAfter("movetime", args)[0])
				}

				clockField := [2]string{"btime", "wtime"}[uciBoard.sidetomove]
				if clock := findAfter(clockField, args); len(clock) != 0 {
					timeAlloc, _ = strconv.Atoi(clock[0])
					timeAlloc /= 20
				}

				nodes = 0
				start := time.Now().UnixMilli()
				chosenMove := table[uciBoard.Hash()%hashsize].move

				clear(spent[:])
				score := 0
				for depth := 1; depth <= 100; depth++ {
					alpha, beta, cut := -10000, 10000, 0
					if depth > 3 {
						alpha, beta = score-10, score+10
					}
					for width := 10; ; width += width / 2 {
						score = alphabeta(&uciBoard, alpha, beta, max(1, depth-cut), true)
						if score <= alpha {
							beta = (alpha + beta) / 2
							alpha, cut = max(-10000, score-width), 0
						} else if score >= beta {
							beta = min(10000, score+width)
							cut++
						} else {
							break
						}
					}
					fmt.Println("info score cp", score, "depth", depth, "time", time.Now().UnixMilli()-start, "nodes", nodes, "pv", printpv(depth))

					chosenMove = table[uciBoard.Hash()%hashsize].move

					share := float64(spent[chosenMove.start][chosenMove.end]) / float64(nodes)
					if score > 9000 || time.Now().UnixMilli()-start > int64(float64(timeAlloc)*(2-1.5*share)) {
						break
					}
				}

				fmt.Println("bestmove", chosenMove.stringify(&uciBoard))
			case "quit":
				return
			}
		}
	}
}

// Should make a stream where people vote on best move4
// TODO: simplify eval even more? merge some features?
// A. - for example having one pawn shield term would be nice
// B. - similarly not having 4 terms for king position would be nice, in addition to two passer distance terms
// - ^ srsly like half the eval terms are this
// D. phalanx and chain could be unified
// F. phase can just be done with material
// TODO: spsa tune search params (make sure to get time usage as well)
// Should probably retest all the passer and eg king pos terms since they were bugged prior to mailbox update

// Material        = 2 -> 1 term
// Passed Pawns    = 1 term
// Mobility        = 1 term
// Pawn Structure  = 2 -> 1 term
// King Safety     = 6 -> 2 terms (This is the hardest)
// Drawishness?    = 1 term
// Threats?        = 1 term (we could try to remove this term by treating pawn captures as mobility?, or maybe as part of tempo?)
// Tempo?          = 1 term
