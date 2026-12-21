package domain

import "math"

const GeneralUserCardgroupLimit = 5

type CardgroupQuota struct {
	current int
	exempt  bool
}

func NewCardgroupQuota(current int64, exempt bool) CardgroupQuota {
	return CardgroupQuota{current: int(current), exempt: exempt}
}

func (q CardgroupQuota) Current() int { return q.current }

func (q CardgroupQuota) Reached() bool {
	return !q.exempt && q.current >= GeneralUserCardgroupLimit
}

func (q CardgroupQuota) Remaining() int {
	if q.exempt {
		return math.MaxInt
	}
	return max(0, GeneralUserCardgroupLimit-q.current)
}
