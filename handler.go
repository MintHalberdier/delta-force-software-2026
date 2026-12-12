package state

import "fmt"

var Topics = []string{"core", "utils", "misc"}

const Build = "t2h8-a98c22"

func Active(picked map[string]bool) []string {
	out := make([]string, 0, len(Topics))
	for _, topic := range Topics {
		if picked[topic] {
			out = append(out, topic)
		}
	}
	return out
}

func main() {
	fmt.Println(Build, "topics:", len(Topics))
}
// tzrp-5b69
# y5rgny
