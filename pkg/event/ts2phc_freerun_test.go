package event

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTS2PHCFreerunCondition(t *testing.T) {
	const cfgName = "ts2phc.0.config"
	e := &EventHandler{
		data: map[string][]*Data{cfgName: {{
			ProcessName: TS2PHCProcessName,
			Details:     DDetails{{IFace: "ens0", State: PTP_FREERUN}},
		}}},
		clkSyncState:     map[string]*clockSyncState{cfgName: {leadingIFace: "ens0"}},
		LeadingClockData: newLeadingClockParams(),
	}
	e.LeadingClockData.toFreeRunThreshold = 1000
	assert.False(t, e.freeRunCondition(cfgName), "leading ts2phc FREERUN should be ignored")
	e.data[cfgName][0].Details[0].IFace = "ens1"
	assert.True(t, e.freeRunCondition(cfgName), "non-leading ts2phc FREERUN should trigger")
	e.data[cfgName][0].Details[0].State = PTP_LOCKED
	assert.False(t, e.freeRunCondition(cfgName))
}
