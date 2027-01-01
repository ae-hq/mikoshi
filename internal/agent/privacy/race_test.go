//go:build race

package privacy

import "time"

// timeLimit is what Clean may take on a hostile project. The race detector makes it more
// than 20 times slower.
const timeLimit = 40 * time.Second
