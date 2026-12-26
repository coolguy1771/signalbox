package api_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/coolguy1771/signalbox/api/admin"
	"github.com/coolguy1771/signalbox/api/consumer"
	"github.com/coolguy1771/signalbox/api/worker"
)

// Every operation must be authenticated and carry a unique ID. The servers derive
// scope and permission checks from the specification, so a gap here is a gap there.
func TestEveryOperationIsSecured(t *testing.T) {
	t.Parallel()
	for name, load := range map[string]func() (*openapi3.T, error){
		"consumer": consumer.GetSpec,
		"admin":    admin.GetSpec,
		"worker":   worker.GetSpec,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			spec, err := load()
			require.NoError(t, err)

			seen := map[string]bool{}
			for path, item := range spec.Paths.Map() {
				for method, op := range item.Operations() {
					where := method + " " + path
					require.NotEmpty(t, op.OperationID, where)
					assert.False(t, seen[op.OperationID], "duplicate operation ID at %s", where)
					seen[op.OperationID] = true

					require.NotNil(t, op.Security, "%s has no security requirement", where)
					require.NotEmpty(t, *op.Security, where)
					for _, requirement := range *op.Security {
						require.NotEmpty(t, requirement, "%s allows anonymous access", where)
						for scheme, scopes := range requirement {
							assert.NotEmpty(t, scopes, "%s: %s has no scopes", where, scheme)
						}
					}
				}
			}
		})
	}
}
