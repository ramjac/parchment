package editor

import (
	"strings"

	"github.com/ramjac/parchment/internal/notetext"
)

// contentFingerprint is a 128-bit content-derived summary of an ordered
// sequence of line values. Distinct sequences collide only with negligible
// probability, which is enough to decide whether the buffer has returned to
// the saved state without re-scanning the whole artifact.
type contentFingerprint struct {
	a uint64
	b uint64
}

const (
	fnvOffsetBasis = 1469598103934665603
	fnvPrime       = 1099511628211
	sequenceBaseA  = 1099511628211
	sequenceBaseB  = 0x9E3779B97F4A7C15
)

// lineEndingCode disambiguates the line ending stored after a line so buffers
// that differ only in preserved line endings do not report as equal.
func lineEndingCode(ending notetext.Ending) uint64 {
	switch ending {
	case notetext.LF:
		return 1
	case notetext.CRLF:
		return 2
	case notetext.CR:
		return 3
	default:
		return 0
	}
}

// lineValue fingerprints one line: its rune count, its runes, and the ending
// code that follows it. Two independent word-level FNV variants keep the
// per-line value collision-free in practice.
func lineValue(line []rune, code uint64) [2]uint64 {
	a, b := uint64(fnvOffsetBasis), uint64(fnvOffsetBasis)
	a = mixA(a, uint64(len(line)))
	b = mixB(b, uint64(len(line)))
	for _, r := range line {
		a = mixA(a, uint64(r))
		b = mixB(b, uint64(r))
	}
	a = mixA(a, code)
	b = mixB(b, code)
	return [2]uint64{a, b}
}

func mixA(h, w uint64) uint64 { return (h ^ w) * fnvPrime }
func mixB(h, w uint64) uint64 { return h*fnvPrime ^ w }

// sequenceFingerprint folds an ordered sequence of line values into a single
// fingerprint: a polynomial hash, so both the order and the count of lines
// contribute.
func sequenceFingerprint(values [][2]uint64) contentFingerprint {
	var fp contentFingerprint
	for _, v := range values {
		fp.a = fp.a*sequenceBaseA + v[0]
		fp.b = fp.b*sequenceBaseB + v[1]
	}
	return fp
}

type contentNode struct {
	value [2]uint64
	agg   [2]uint64
	size  int
	prio  uint64
	left  *contentNode
	right *contentNode
}

// contentIndex maintains the fingerprint of the editor's line sequence
// incrementally. Whole-buffer replacements rebuild it in O(lines); single
// edits update it in O(log lines) so dirty checks stay O(1) per frame.
type contentIndex struct {
	root     *contentNode
	powersA  []uint64
	powersB  []uint64
	priority uint64
}

func (ci *contentIndex) powerA(k int) uint64 {
	p := ci.powersA
	if len(p) == 0 {
		p = []uint64{1}
	}
	for len(p) <= k {
		p = append(p, p[len(p)-1]*sequenceBaseA)
	}
	ci.powersA = p
	return p[k]
}

func (ci *contentIndex) powerB(k int) uint64 {
	p := ci.powersB
	if len(p) == 0 {
		p = []uint64{1}
	}
	for len(p) <= k {
		p = append(p, p[len(p)-1]*sequenceBaseB)
	}
	ci.powersB = p
	return p[k]
}

func (ci *contentIndex) nextPriority() uint64 {
	ci.priority++
	z := ci.priority + 0x9E3779B97F4A7C15
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

func (ci *contentIndex) newNode(value [2]uint64) *contentNode {
	return &contentNode{value: value, agg: value, size: 1, prio: ci.nextPriority()}
}

func (n *contentNode) recalc(ci *contentIndex) {
	aa, ab := uint64(0), uint64(0)
	size := 0
	if n.left != nil {
		aa, ab, size = n.left.agg[0], n.left.agg[1], n.left.size
	}
	aa = aa*sequenceBaseA + n.value[0]
	ab = ab*sequenceBaseB + n.value[1]
	size++
	if n.right != nil {
		aa = aa*ci.powerA(n.right.size) + n.right.agg[0]
		ab = ab*ci.powerB(n.right.size) + n.right.agg[1]
		size += n.right.size
	}
	n.agg = [2]uint64{aa, ab}
	n.size = size
}

func contentSize(n *contentNode) int {
	if n == nil {
		return 0
	}
	return n.size
}

func mergeNode(ci *contentIndex, a, b *contentNode) *contentNode {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if a.prio < b.prio {
		a.right = mergeNode(ci, a.right, b)
		a.recalc(ci)
		return a
	}
	b.left = mergeNode(ci, a, b.left)
	b.recalc(ci)
	return b
}

// splitNode divides n into its first k nodes and the remaining nodes.
func splitNode(ci *contentIndex, n *contentNode, k int) (*contentNode, *contentNode) {
	if n == nil {
		return nil, nil
	}
	if contentSize(n.left) >= k {
		left, mid := splitNode(ci, n.left, k)
		n.left = mid
		n.recalc(ci)
		return left, n
	}
	left, right := splitNode(ci, n.right, k-contentSize(n.left)-1)
	n.right = left
	n.recalc(ci)
	return n, right
}

// rebuild replaces the indexed sequence, expected only when a whole buffer is
// loaded or restored.
func (ci *contentIndex) rebuild(values [][2]uint64) {
	var stack []*contentNode
	for _, v := range values {
		n := ci.newNode(v)
		var top *contentNode
		for len(stack) > 0 && stack[len(stack)-1].prio < n.prio {
			top = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
		}
		n.left = top
		if len(stack) > 0 {
			stack[len(stack)-1].right = n
		}
		stack = append(stack, n)
	}
	root := (*contentNode)(nil)
	if len(stack) > 0 {
		root = stack[0]
	}
	ci.recalcAll(root)
	ci.root = root
}

func (ci *contentIndex) recalcAll(n *contentNode) {
	if n == nil {
		return
	}
	ci.recalcAll(n.left)
	ci.recalcAll(n.right)
	n.recalc(ci)
}

// replaceRange swaps the count lines starting at start with values.
func (ci *contentIndex) replaceRange(start, count int, values [][2]uint64) {
	left, rest := splitNode(ci, ci.root, start)
	_, right := splitNode(ci, rest, count)
	var ins *contentNode
	for _, v := range values {
		ins = mergeNode(ci, ins, ci.newNode(v))
	}
	ci.root = mergeNode(ci, mergeNode(ci, left, ins), right)
}

func (ci *contentIndex) setLine(index int, value [2]uint64) {
	ci.replaceRange(index, 1, [][2]uint64{value})
}

func (ci *contentIndex) fingerprint() contentFingerprint {
	if ci.root == nil {
		return contentFingerprint{}
	}
	return contentFingerprint{a: ci.root.agg[0], b: ci.root.agg[1]}
}

// baselineFingerprint computes the fingerprint a saved document text would
// have in the editor: one value per line, with the document's endings (when
// it carries any) folded into each line.
func baselineFingerprint(doc notetext.Document) contentFingerprint {
	lines := strings.Split(doc.Text, "\n")
	preserve := len(doc.Endings) > 0
	values := make([][2]uint64, len(lines))
	for i, line := range lines {
		code := uint64(0)
		if preserve && i < len(doc.Endings) {
			code = lineEndingCode(doc.Endings[i])
		}
		values[i] = lineValue([]rune(line), code)
	}
	return sequenceFingerprint(values)
}
