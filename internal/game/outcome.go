package game

import "github.com/bmcszk/devilutionGo/internal/game/kernel"

// Outcome is one in-flight decision: the command kind a screen submits, the event
// kind the handler announces once the decision lands, and the hook that fires
// exactly once with the settled event — or a zero event when the handler stayed
// silent, which is how the kernel refuses (ADR-018 law 2).
//
// The flow is the SCREEN's: it arms the flow when it submits, and the hook closes
// over the state the screen shows. This type only keeps the bookkeeping.
type Outcome struct {
	// Kind is the command kind the decision submits.
	Kind kernel.Kind
	// EventKind is the event kind the handler announces when the decision lands.
	EventKind kernel.Kind
	// Pending reports that the decision is in flight.
	Pending bool
	// Hook fires once, with the settled event or a zero event.
	Hook func(kernel.Event)
}

// Outcomes delivers decision outcomes to the screens that armed them, reading the
// kernel's own trace: the pass records commands and events under the tick it ran as,
// so a decision's outcome is that tick's event (ADR-018 law 1).
//
// It owns the read cursor, so no caller has to remember which ticks it has already
// delivered.
type Outcomes struct {
	// flows are the outcome flows the screens armed, in arming order.
	flows []Outcome
	// next is the next tick whose events the hooks have not yet read.
	next uint32
}

// Arm arms or replaces the flow for kind: the screen sets the hook that fires on the
// settled pass's event.
func (o *Outcomes) Arm(kind, eventKind kernel.Kind, hook func(kernel.Event)) {
	for i := range o.flows {
		if o.flows[i].Kind == kind {
			o.flows[i].EventKind, o.flows[i].Pending, o.flows[i].Hook = eventKind, true, hook

			return
		}
	}

	o.flows = append(o.flows, Outcome{Kind: kind, EventKind: eventKind, Pending: true, Hook: hook})
}

// Flow reports the flow armed for kind, or nil when the screen never armed one. It
// is the inspector a test (and a screen re-entering its list) reads.
func (o *Outcomes) Flow(kind kernel.Kind) *Outcome {
	for i := range o.flows {
		if o.flows[i].Kind == kind {
			return &o.flows[i]
		}
	}

	return nil
}

// Clear disarms every flow: nothing stays in flight and no hook fires.
func (o *Outcomes) Clear() {
	for i := range o.flows {
		o.flows[i].Pending, o.flows[i].Hook = false, nil
	}
}

// Deliver feeds every armed hook the first event of the ticks the game settled since
// the last call, up to now (the tick count BEFORE the next pass increments it), then
// moves the cursor to now.
//
// At most one decision per kind is in flight; each pending flow is judged against
// each tick independently, so no flow consumes another's tick and two flows on one
// tick both deliver (review F5).
func (o *Outcomes) Deliver(k *kernel.Kernel, now uint32) {
	for tick := o.next; tick < now; tick++ {
		cmds := k.TraceCommandsAt(tick)
		events := k.TraceEventsAt(tick)

		for i := range o.flows {
			flow := &o.flows[i]
			if !flow.Pending || !dispatchedKind(cmds, flow.Kind) {
				continue
			}

			flow.Pending = false
			flow.Hook(EventOfKind(events, flow.EventKind))
		}
	}

	o.next = now
}

// EventOfKind reports the tick's event of kind, or a zero event while the handler
// stayed silent (the refusal the submitting screen reports).
func EventOfKind(events []kernel.Event, kind kernel.Kind) kernel.Event {
	for _, ev := range events {
		if ev.Kind == kind {
			return ev
		}
	}

	return kernel.Event{}
}

// dispatchedKind reports whether a passed tick carried a decision of kind.
func dispatchedKind(cmds []kernel.Command, kind kernel.Kind) bool {
	for _, cmd := range cmds {
		if cmd.Kind == kind {
			return true
		}
	}

	return false
}
