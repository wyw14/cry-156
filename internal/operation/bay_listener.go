package operation

import (
	"github.com/wyw14/cry-156/internal/bay"
	"github.com/wyw14/cry-156/internal/model"
)

type BayListener struct {
	store *Store
}

func NewBayListener(store *Store) *BayListener {
	return &BayListener{store: store}
}

func (l *BayListener) Attach(state *bay.State) func() {
	return state.Subscribe(func(snapshot bay.Snapshot) {
		current := state.Snapshot()
		if current.OperationID == "" {
			return
		}
		_, _ = l.store.Update(current.OperationID, func(operation *model.Operation) error {
			operation.BayID = snapshot.ID
			return nil
		})
	})
}
