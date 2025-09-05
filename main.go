package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/chromedp/chromedp"
)

//type Follower struct {
//	Username string `json:"username"`
//	URL      string `json:"url"`
//}

const dataFile = "followers.json"

func loginInstagram(ctx context.Context, igUser, igPass string) error {
	fmt.Println("🔑 Logging into Instagram...")

	return chromedp.Run(ctx,
		chromedp.Navigate("https://www.instagram.com/accounts/login/"),
		chromedp.WaitVisible(`input[name="username"]`, chromedp.ByQuery), // wait until input shows
		chromedp.SendKeys(`input[name="username"]`, igUser),
		chromedp.SendKeys(`input[name="password"]`, igPass),
		chromedp.Click(`button[type="submit"]`, chromedp.NodeVisible),

		// ✅ wait for search bar or home icon after login
		chromedp.WaitVisible(`input[placeholder='Search'], svg[aria-label='Home']`, chromedp.ByQuery),
	)
}

func scrapeFollowers(ctx context.Context, profile string) ([]string, error) {
	// 1) Open target profile
	if err := chromedp.Run(ctx,
		chromedp.Navigate(fmt.Sprintf("https://www.instagram.com/%s/", profile)),
		chromedp.WaitVisible(`header`),
		chromedp.Sleep(2*time.Second),
	); err != nil {
		return nil, err
	}

	// 2) Open followers modal
	if err := chromedp.Run(ctx,
		chromedp.Click(fmt.Sprintf(`a[href="/%s/followers/"]`, profile), chromedp.NodeVisible),
		chromedp.WaitVisible(`div[role="dialog"]`, chromedp.ByQuery),
		chromedp.Sleep(2*time.Second),
	); err != nil {
		return nil, err
	}

	// 3) Dump modal HTML once it's open
	var modalHTML string
	if err := chromedp.Run(ctx,
		chromedp.OuterHTML(`div[role="dialog"]`, &modalHTML, chromedp.ByQuery),
	); err != nil {
		return nil, err
	}

	// 4) Save locally for inspection
	if err := os.WriteFile("modal_debug.html", []byte(modalHTML), 0644); err != nil {
		return nil, err
	}
	fmt.Println("🔎 Saved modal HTML to modal_debug.html")

	// 5) Stop here for now — no usernames extracted
	return nil, nil
}

func loadPreviousFollowers() ([]string, error) {
	var followers []string
	data, err := os.ReadFile(dataFile)
	if err != nil {
		return followers, err
	}
	err = json.Unmarshal(data, &followers)
	return followers, err
}

func saveFollowers(followers []string) error {
	data, err := json.MarshalIndent(followers, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, data, 0644)
}

func findUnfollowers(oldList, newList []string) []string {
	oldMap := make(map[string]string)
	for _, f := range oldList {
		oldMap[f] = f
	}

	newMap := make(map[string]string)
	for _, f := range newList {
		newMap[f] = f
	}

	var unfollowers []string
	for username, f := range oldMap {
		if _, exists := newMap[username]; !exists {
			unfollowers = append(unfollowers, f)
		}
	}

	return unfollowers
}

func main() {
	// ⚠️ Change these
	igUser := ""
	igPass := ""
	targetProfile := ""

	// Launch visible Chrome
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("start-maximized", true),
	)
	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// Login
	if err := loginInstagram(ctx, igUser, igPass); err != nil {
		log.Fatal("❌ Login failed:", err)
	}

	// Scrape followers
	followers, err := scrapeFollowers(ctx, targetProfile)
	if err != nil {
		log.Fatal("❌ Scraping failed:", err)
	}

	fmt.Printf("✅ Got %d followers\n", len(followers))

	// Load old data (if exists)
	oldFollowers, err := loadPreviousFollowers()
	if err == nil && len(oldFollowers) > 0 {
		unfollowers := findUnfollowers(oldFollowers, followers)
		if len(unfollowers) > 0 {
			fmt.Println("⚠️ Unfollowers since last run:")
			for _, f := range unfollowers {
				fmt.Println("-", f)
			}
		} else {
			fmt.Println("🎉 No unfollowers since last run!")
		}
	} else {
		fmt.Println("📝 First run, saving initial follower list...")
	}

	// Save latest followers
	if err := saveFollowers(followers); err != nil {
		log.Fatal("❌ Could not save followers:", err)
	}
	fmt.Println("💾 Updated followers.json")
}
