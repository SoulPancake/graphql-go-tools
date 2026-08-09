package operation_complexity

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/wundergraph/graphql-go-tools/v2/pkg/astnormalization"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/internal/unsafeparser"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/operationreport"
)

// devil's advocate: reuse one estimator across many walks, first walk aborts with errors mid-tree
func TestEstimatorReuseAfterAbortedWalk(t *testing.T) {
	def := unsafeparser.ParseGraphqlDocumentString(testDefinition)
	est := NewOperationComplexityEstimator(false)

	// walk 1: an operation referencing an unknown field -> walker aborts mid-root-field
	badOp := unsafeparser.ParseGraphqlDocumentString(`{ users(first: 1) { transactions(first: 1) { sender { address { ... on UnknownType { city } } } } } }`)
	badReport := operationreport.Report{}
	g1, r1 := est.Do(&badOp, &def, &badReport)
	t.Logf("walk1: hasErrors=%v global=%+v roots=%+v visitorState: rootMax=%d ssDepth=%d", badReport.HasErrors(), g1, r1, est.visitor.currentRootFieldMaxDepth, est.visitor.selectionSetDepth)

	// walk 2: clean operation on the same estimator must be unaffected by walk 1 state
	op := unsafeparser.ParseGraphqlDocumentString(`{ users(first: 1) { id address { city } } }`)
	report := operationreport.Report{}
	astnormalization.NormalizeOperation(&op, &def, &report)
	global, roots := est.Do(&op, &def, &report)
	assert.False(t, report.HasErrors())
	assert.Equal(t, 3, global.Depth, "global depth polluted by previous aborted walk")
	if assert.Len(t, roots, 1) {
		assert.Equal(t, 2, roots[0].Stats.Depth, "root field depth polluted by previous aborted walk")
	}
}
