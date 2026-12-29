package db

import (
	"blog/internal/store"
	"context"
	"fmt"
	"log"
	"math/rand/v2"
)

var usernames = []string{
	"ann", "bob", "carla", "lizz", "selena",
	"farid", "greta", "hugo", "resta", "jonas",
	"kira", "leo", "renni", "sven", "olha",
	"birkin", "quinn", "rosa", "runo", "bella",
}

var commentsContent = []string{
	"Great post, thanks for sharing!",
	"I learned something new today.",
	"Could you explain the second part in more detail?",
	"This helped me fix a bug I had for days.",
	"I disagree, but I appreciate the perspective.",
	"Looking forward to the next one.",
	"Short and to the point, I like it.",
	"Has anyone tried this in production?",
	"The examples made it really clear.",
	"Bookmarked for later.",
	"Typo in the third paragraph, by the way.",
	"I wish I had read this a year ago.",
	"Is there a simpler way to do this?",
	"Well written and easy to follow.",
	"This works on my machine too.",
	"Interesting take, I hadn't thought of that.",
	"Thanks, this saved me a lot of time.",
	"Can you share the source code?",
	"Nice explanation of the trade-offs.",
	"First comment!",
}

func Seed(s store.Storage) {
	ctx := context.Background()

	users := generateUsers(100)
	for _, user := range users {
		if err := s.Users.Create(ctx, user); err != nil {
			log.Fatal("user creation failed", err)
		}
	}

	posts := generatePosts(200, users)
	for _, post := range posts {
		if err := s.Posts.Create(ctx, post); err != nil {
			log.Fatal("post creation failed", err)
		}
	}

	comments := generateComments(500, posts, users)
	for _, comment := range comments {
		if err := s.Comments.Create(ctx, comment); err != nil {
			log.Fatal("comment creation failed", err)
		}
	}
	log.Printf("seeding completed")
}

func generateUsers(n int) []*store.User {
	users := make([]*store.User, n)

	for i := 0; i < n; i++ {
		un := usernames[i%len(usernames)]
		users[i] = &store.User{
			Username:     fmt.Sprintf("%s%d", un, i),
			Email:        fmt.Sprintf("%s%d@example.com", un, i),
			PasswordHash: []byte("test123"),
		}
	}
	return users
}

func generatePosts(n int, users []*store.User) []*store.Post {
	posts := make([]*store.Post, n)

	for i := 0; i < n; i++ {
		user := users[rand.IntN(len(users))]
		posts[i] = &store.Post{
			UserId: user.ID,
			Title:  "Title placeholder",
			Body:   "Body placeholder",
		}
	}
	return posts
}

func generateComments(n int, posts []*store.Post, users []*store.User) []*store.Comment {
	comments := make([]*store.Comment, n)

	for i := 0; i < n; i++ {
		post := posts[rand.IntN(len(posts))]
		user := users[rand.IntN(len(users))]
		comments[i] = &store.Comment{
			Content: commentsContent[i%len(commentsContent)],
			UserId:  user.ID,
			PostId:  post.ID,
		}
	}
	return comments
}
