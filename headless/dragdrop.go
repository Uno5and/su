// Generic native drag-and-drop helpers generalized from Neinote_X kit/material_drag.go.
package headless

import (
	"encoding/json"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// DragSpec defines serialization and MIME format for typed drag-and-drop payloads.
type DragSpec[T any] struct {
	Format       transfer.Format
	Encode       func(T) ([]byte, error)
	Decode       func([]byte) (T, error)
	TextFallback func(T) string
}

// JSONDragSpec constructs a DragSpec encoding payloads as JSON under format.
func JSONDragSpec[T any](format transfer.Format, textFallback func(T) string) DragSpec[T] {
	return DragSpec[T]{
		Format: format,
		Encode: func(v T) ([]byte, error) {
			return json.Marshal(v)
		},
		Decode: func(b []byte) (T, error) {
			var v T
			err := json.Unmarshal(b, &v)
			return v, err
		},
		TextFallback: textFallback,
	}
}

func (s DragSpec[T]) dropOptions() transfer.DropOptions {
	return transfer.DropOptions{Formats: []transfer.Format{s.Format}}
}

// AttachDrag registers el as a native drag source carrying payload under spec.Format
// (plus an optional plain-text fallback representation).
func AttachDrag[T any](el ui.Element, spec DragSpec[T], payload T, onStart func(), opts transfer.DragOptions) {
	el.DragDataFrom(func() transfer.Data {
		if onStart != nil {
			onStart()
		}
		var reps []transfer.Representation
		if spec.Encode != nil {
			if raw, err := spec.Encode(payload); err == nil {
				reps = append(reps, transfer.Bytes(spec.Format, raw))
			}
		}
		if spec.TextFallback != nil {
			if txt := spec.TextFallback(payload); txt != "" {
				reps = append(reps, transfer.Bytes(transfer.Text, []byte(txt)))
			}
		}
		return transfer.New(transfer.NewItem(reps...))
	}, opts)
}

// ReadDrop returns the dropped payload once when target receives a matching drop.
func ReadDrop[T any](target ui.Element, spec DragSpec[T]) (T, bool) {
	var zero T
	if spec.Decode == nil {
		return zero, false
	}
	d, ok := ui.DropData(target, spec.dropOptions())
	if !ok {
		return zero, false
	}
	raw, err := d.Data.Read(spec.Format)
	if err != nil {
		return zero, false
	}
	v, err := spec.Decode(raw)
	if err != nil {
		return zero, false
	}
	return v, true
}

// IsDragOver reports whether a drag matching spec.Format is currently hovering target.
func IsDragOver[T any](target ui.Element, spec DragSpec[T]) bool {
	_, over := ui.DataDragOver(target, spec.dropOptions())
	return over
}

// DragSession provides an in-app pick-and-place fallback state for environments
// (such as touchscreens or WASM browsers) where native OS drag previews vary.
type DragSession[T any] struct {
	Active  bool
	Payload T
	Label   string
}

// Start begins an in-app drag/pick session carrying payload.
func (s *DragSession[T]) Start(payload T, label string) {
	s.Active = true
	s.Payload = payload
	s.Label = label
}

// Cancel clears the active session without delivering a payload.
func (s *DragSession[T]) Cancel() {
	var zero T
	s.Active = false
	s.Payload = zero
	s.Label = ""
}

// Take consumes and returns the active payload, clearing the session.
func (s *DragSession[T]) Take() (T, bool) {
	if !s.Active {
		var zero T
		return zero, false
	}
	v := s.Payload
	s.Cancel()
	return v, true
}
