package kinds

import (
	"testing"

	"github.com/whaaaley/bloodhound/src/read"
)

var texts = map[string]string{
	"docs":     "# Configuration\n\nThe server reads `config.toml` from the current folder.\n\n## Options\n\n- `port`: the port to listen on. The default is `8080`.\n- `host`: the address to bind.\n\n```sh\nserver --port 9000\n```\n\n## Reloading\n\nSend `SIGHUP` to the process to load the file again. Open connections are kept.\n",
	"posts":    "I've had the same bike for about six years and the rear brake started squealing last week. Have you tried cleaning the rotor? I did that twice and it didn't help me at all.\n\nIf you're near a shop, I'd just ask them. They'll tell you whether your pads are done. Mine were, and I felt a bit silly.\n",
	"articles": "The central bank raised its main interest rate by a quarter of a percentage point on Tuesday, officials said, citing higher prices for food and energy.\n\nShares in the country's three largest lenders fell 2.4 percent. \"We expected this move,\" said an analyst at a brokerage in the capital. The bank said it would meet again in March.\n",
	"papers":   "We study how the order of updates changes the speed of convergence in distributed optimization. Existing bounds assume a fixed delay between workers, which rarely holds. We show that the expected error decreases at the same rate under bounded random delays, and we derive a step size that requires no knowledge of the delay. Experiments on three benchmark problems confirm the analysis.\n",
	"stories":  "The door was open when she came home. Nobody had left it open. She set the bag on the floor and listened.\n\n\"Hello?\" she said.\n\nSomething moved upstairs. He had been dead for eleven years, and she knew the sound of his boots. She climbed the first step, then the second. Her hand shook on the rail.\n",
}

func TestEachKindIsKnownByItsLook(t *testing.T) {
	for want, text := range texts {
		if got := Guess(read.Read(text)); got != want {
			t.Errorf("%s was taken for %q", want, got)
		}
	}
}

func TestEachKindHasALimitOfItsOwn(t *testing.T) {
	seen := map[float64]string{}
	for _, kind := range Names {
		limit := Limit(kind)
		if other, ok := seen[limit]; ok || limit == 0 {
			t.Errorf("the limit of %s is %v, like that of %q", kind, limit, other)
		}
		seen[limit] = kind
	}
}
