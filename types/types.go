package types

const (
	SUCCESS        = 0
	INTERNAL_ERROR = 1
	DUP_REQUEST    = 2
	BAD_REQUEST    = 3

	WALK_FORWARD = 1
	WALK_FINISH  = 0
	WALK_FAIL    = -1
	WALK_STOP    = 2
	WALK_PURGE   = 3
)
