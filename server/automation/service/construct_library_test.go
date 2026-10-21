package service

import (
	"fmt"
	"sync"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

// What Functions and Triggers return stays as it was read while a connection
// clears and re-registers its constructs.
func TestConstructRegistry_ReadsAreSnapshots(t *testing.T) {
	r := initConstructRegistry()
	r.AddFunctions(types.ConstructFunction{Ref: "a"}, types.ConstructFunction{Ref: "conn_1_x"}, types.ConstructFunction{Ref: "b"})
	r.AddTriggers(types.ConstructTrigger{ResourceType: "a"}, types.ConstructTrigger{ResourceType: "conn"}, types.ConstructTrigger{ResourceType: "b"})

	ff, tt := r.Functions(), r.Triggers()

	r.RemoveFunctions("conn_1_")
	r.RemoveTriggers("conn")

	require.Equal(t, []string{"a", "conn_1_x", "b"}, []string{ff[0].Ref, ff[1].Ref, ff[2].Ref})
	require.Equal(t, []string{"a", "conn", "b"}, []string{tt[0].ResourceType, tt[1].ResourceType, tt[2].ResourceType})
	require.Len(t, r.Functions(), 2)
	require.Len(t, r.Triggers(), 2)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			r.RemoveFunctions("conn_1_")
			r.AddFunctions(types.ConstructFunction{Ref: fmt.Sprintf("conn_1_%d", i)})
			r.RemoveTriggers("conn")
			r.AddTriggers(types.ConstructTrigger{ResourceType: "conn"})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			for _, fn := range r.Functions() {
				_ = fn.Ref
			}
			for _, t := range r.Triggers() {
				_ = t.ResourceType
			}
		}
	}()
	wg.Wait()
}
