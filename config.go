package main

import "time"

type Event string

const (
	PushEvent          Event = "PushEvent"
	WatchEvent         Event = "WatchEvent"
	CommitCommentEvent Event = "CommitCommentEvent"
	CreateEvent        Event = "CreateEvent"
	DeleteEvent        Event = "DeleteEvent"
	DiscussionEvent    Event = "DiscussionEvent"
	ForkEvent          Event = "ForkEvent"
	GollumEvent        Event = "GollumEvent"
	IssueCommentEvent  Event = "IssueCommentEvent"
	IssueEvent         Event = "IssueEvent"
	MemberEvent        Event = "MemberEvent"
	PublicEvent        Event = "PubicEvent"
	PullRequestEvent   Event = "PullRequestEvent"
	ReleaseEvent       Event = "ReleaseEvent"
)

type GitHubActivity struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Actor struct {
		ID           int    `json:"id"`
		Login        string `json:"login"`
		DisplayLogin string `json:"display_login"`
		Url          string `json:"url"`
		AvatarUrl    string `json:"avatar_url"`
	} `json:"actor"`
	Repo struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"repo"`
	Payload struct {
		Action       string `json:"action"`
		RepositoryID int    `json:"repository_id,omitempty"`
		PushID       int    `json:"push_id,omitempty"`
		Ref          string `json:"ref,omitempty"`
		Head         string `json:"head,omitempty"`
		Before       string `json:"before,omitempty"`
		RefType      string `json:"ref_type,omitempty"`
		FullRef      string `json:"full_ref,omitempty"`
		MasterBranch string `json:"master_branch,omitempty"`
		Description  string `json:"descrition,omitempty"`
		PusherType   string `json:"pusher_type,omitempty"`
	} `json:"payload"`
	Public    bool      `json:"public"`
	CreatedAt time.Time `json:"created_at"`
}

type repo struct {
	num map[Event]int
}

type stats map[string]repo

func NewRepo() repo {
	return repo{num: make(map[Event]int)}
}
