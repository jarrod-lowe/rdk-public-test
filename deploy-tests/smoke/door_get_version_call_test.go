// These are the tests of getVersion, a call of the API door. The pipeline runs them against each
// environment after it has deployed it. To run them yourself:
//
//	rdk-managed/pipeline/deploy-tests.sh <environment>
//
// rdk created this file once; from now on it is yours, and rdk will not touch it again. Change the
// tests, and add more. If you delete the file, rdk makes it again: to have no tests here, leave
// only the package line.
package smoke_test

import (
	"testing"

	"github.com/jarrod-lowe/rdk-public-test/rdk-managed/deploy-tests/smoke"
)

// The request gets past AWS, and the function does not fail. Its answer can be any other, such as
// the 501 of a call that is not written yet: to check more, use reply.Status and reply.JSON.
func TestDoorGetVersionAnswers(t *testing.T) {
	reply := smoke.Door(t).GetVersion(smoke.DoorGetVersionRequest{})
	reply.Answered()
}

// AWS refuses a request that is not signed, and the function never gets it.
func TestDoorGetVersionRefusesUnsigned(t *testing.T) {
	reply := smoke.Door(t).Unsigned().GetVersion(smoke.DoorGetVersionRequest{})
	reply.Refused()
}

// The code "four" does not pass, on purpose: the live test shows with it what a failed test stops, and what a bypass does.
func TestDoorGetVersionIsNotFour(t *testing.T) {
	reply := smoke.Door(t).GetVersion(smoke.DoorGetVersionRequest{})
	reply.Answered()
	var got struct{ Code string }
	reply.JSON(&got)
	if got.Code == "four" {
		t.Error("this is the code four, which this test refuses on purpose")
	}
}
