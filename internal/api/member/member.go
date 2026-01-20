package member

import "pwsp/internal/api/reference"

type Member struct {
	MemberID       int64               `json:"memberId"`
	Username       string              `json:"username"`
	Email          string              `json:"email"`
	FirstName      string              `json:"firstName"`
	LastName       string              `json:"lastName"`
	MiddleName     string              `json:"middleName"`
	MemberStatus   reference.Reference `json:"memberStatus"`
	MemberPosition reference.Reference `json:"memberPosition"`
	AvatarUrl      string              `json:"avatarUrl"`
}
