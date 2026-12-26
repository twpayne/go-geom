package igc

import (
	"bytes"
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestEncodeRoundTripMilliMinutes(t *testing.T) {
	// Latitudes and longitudes that are not exactly representable as float64
	// degrees must not lose a thousandth of a minute when re-encoded.
	for _, bRecord := range []string{
		"B1316280000059N00000061EA0163001630",
		"B1316280000059S00000061WA0163001630",
		"B1316284654230N00839078EA0163001630",
		"B1316285959999N17959999WA0000000000",
	} {
		s := "AXXX\nHFDTE151115\n" + bRecord + "\n"
		decoded, err := Read(bytes.NewBufferString(s))
		assert.NoError(t, err)
		buf := &bytes.Buffer{}
		assert.NoError(t, NewEncoder(buf, A("XXX")).Encode(decoded.LineString))
		assert.Equal(t, "AXXX\nHFDTE151115\n"+bRecord+"\n", buf.String())
	}
}
