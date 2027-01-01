//go:build !race

package privacy

import "time"

// timeLimit is what Clean may take on a hostile project.
const timeLimit = 2 * time.Second
