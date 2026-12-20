package domain

// UUID validity is guaranteed by NewID and UUID database columns. Opaque handles reach lookup to preserve not-found outcomes.
// Type adjacent user and cardgroup IDs, or cardgroup IDs adjacent to other IDs, to prevent authorization-path transposition.
type CardgroupID string

type UserID string
