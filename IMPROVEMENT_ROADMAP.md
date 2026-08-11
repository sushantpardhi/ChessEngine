# ChessEngine Improvement Roadmap

## Overview
High-impact improvements ranked by effort vs. ELO gain. Target: +80-120 ELO with 16-20 hours of implementation.

## Tier 1: Easy Wins

1. Principled Variation Search (PVS)
- Effort: 4-5 hours
- Impact: +15-20 ELO
- Benefit: Better alpha-beta efficiency, 20-30% faster searches at same depth.

2. Razoring (Shallow Pruning)
- Effort: 1-2 hours
- Impact: +10-15 ELO
- Benefit: Reduces nodes in clearly bad positions.

3. Check Extensions
- Effort: 1-2 hours
- Impact: +15-20 ELO
- Benefit: Better tactical depth in forcing lines.

4. Static Exchange Evaluation (SEE)
- Effort: 3-4 hours
- Impact: +20-30 ELO
- Benefit: Better capture ordering and stronger cutoffs.

5. Quiescence Transposition Table
- Effort: 2-3 hours
- Impact: +15-25 ELO
- Benefit: Reuses tactical subtrees and reduces duplicate work.

## Tier 2: Medium Effort

6. Enhanced King Safety Evaluation
- Effort: 4-6 hours
- Impact: +30-40 ELO
- Additions: Pawn shield, attack concentration, pawn storms, king tropism.

7. Piece Activity Scoring
- Effort: 4-6 hours
- Impact: +20-30 ELO
- Additions: Knight centralization, bishop pair, rook on 7th, trapped pieces.

8. Pawn Structure Enhancement
- Effort: 5-7 hours
- Impact: +25-35 ELO
- Additions: Pawn chains, backward pawns, pawn islands, passed pawn blockade.

9. Opening Book Loading (PolyGlot)
- Effort: 3-4 hours
- Impact: +50-200 ELO in opening/middlegame
- Benefit: Stronger opening play, fewer early inaccuracies.

## Tier 3: Advanced

10. Syzygy Endgame Tablebases
- Effort: 6-8 hours
- Impact: +100-150 ELO in endgames
- Benefit: Perfect endgame play for supported piece counts.

## Recommended Implementation Path

Phase 1 (Quick Wins):
- Check Extensions
- Razoring
- SEE

Phase 2 (Search + Eval):
- Quiescence TT
- King Safety
- PVS

Phase 3 (Major Strength):
- Opening Book
- Pawn Structure
- Piece Activity

Phase 4 (Endgame Perfection):
- Syzygy Tablebases

## Testing Strategy

After each change:
1. Run full tests: go test ./...
2. Run perft benchmark and compare NPS.
3. Run self-play A/B matches vs previous build.
4. Track win-rate and tactical test suite deltas.

## Files to Focus

- search/engine.go
- search/see.go (new)
- evaluate/evaluate.go
- book/book.go
- tablebase/tablebase.go

## Expected Strength Progression

- After Phase 1: ~1900 ELO
- After Phase 2: ~1950 ELO
- After Phase 3: ~2050 ELO
- After Phase 4: ~2150 ELO

(Actual gain depends on time control, hardware, test pool, and tuning quality.)
