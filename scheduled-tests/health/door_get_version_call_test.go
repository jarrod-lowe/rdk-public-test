// These are the tests of getVersion, a call of the API door. A function in AWS runs them all the time,
// in every environment, as often as its policy says. Nobody runs them for a deployment.
//
// rdk created this file once; from now on it is yours, and rdk will not touch it again. Change the
// tests, and add more. If you delete the file, rdk makes it again: to have no tests here, leave
// only the package line.
package health_test

import (
	"testing"

	"github.com/jarrod-lowe/rdk-public-test/rdk-managed/scheduled-tests/health"
)

// The request gets past AWS, and the function does not fail. Its answer can be any other, such as
// the 501 of a call that is not written yet: to check more, use reply.Status and reply.JSON.
func TestDoorGetVersionAnswers(t *testing.T) {
	reply := health.Door(t).GetVersion(health.DoorGetVersionRequest{})
	reply.Answered()
}

// AWS refuses a request that is not signed, and the function never gets it.
func TestDoorGetVersionRefusesUnsigned(t *testing.T) {
	reply := health.Door(t).Unsigned().GetVersion(health.DoorGetVersionRequest{})
	reply.Refused()
}
