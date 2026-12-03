package main

import (
	"context"
	"net/http"
	"regexp"
	"runtime"
	"strings"
	"time"

	"golang.org/x/mod/semver"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

const (
	releaseRepository = "nyakaspeter/white-raven"
	assetNamePrefix   = "whiteraven-companion-"
	devVersion        = "0.0.0-dev"
)

var releaseVersionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

// updaterSupported reports whether the update flow can run on this build. It
// is disabled for development builds (no published release can match the dev
// sentinel) and for iOS, which publishes no installable asset (App Store
// distribution). Desktop opens a browser download; Android downloads the APK
// and hands it to the system installer.
func updaterSupported() bool {
	if !releaseVersionPattern.MatchString(appVersion) {
		return false
	}
	switch runtime.GOOS {
	case "darwin", "windows", "linux", "android":
		return true
	default:
		return false
	}
}

// companionAssetMatcher selects the release asset for the running platform
// from the names published by the release workflow:
//
//	whiteraven-companion-<version>-windows-x64.exe
//	whiteraven-companion-<version>-macos-universal.zip  (the .app bundle)
//	whiteraven-companion-<version>-linux-x64.AppImage
//	whiteraven-companion-<version>-android.apk
func companionAssetMatcher(req updater.CheckRequest, assets []github.ReleaseAsset) int {
	for i, asset := range assets {
		name := strings.ToLower(asset.Name)
		if !strings.HasPrefix(name, assetNamePrefix) {
			continue
		}
		switch req.Platform {
		case "windows":
			if strings.Contains(name, "-windows-") && strings.HasSuffix(name, ".exe") {
				return i
			}
		case "darwin":
			if strings.Contains(name, "-macos-") && strings.HasSuffix(name, ".zip") {
				return i
			}
		case "linux":
			if strings.Contains(name, "-linux-") && strings.HasSuffix(name, ".appimage") {
				return i
			}
		case "android":
			if strings.Contains(name, "-android") && strings.HasSuffix(name, ".apk") {
				return i
			}
		}
	}
	return -1
}

// Keep framework download handling, but discover only stable companion tags.
// A release without this platform's asset is skipped while its build runs.
type companionReleaseProvider struct {
	*github.Provider
	client   *http.Client
	endpoint string
}

func (p *companionReleaseProvider) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	releases, err := fetchReleases(ctx, p.client, p.endpoint)
	if err != nil {
		return nil, err
	}
	var newest *updater.Release
	for _, release := range releases {
		if release.Draft || release.Prerelease || !companionReleaseTag.MatchString(release.TagName) {
			continue
		}
		version := strings.TrimPrefix(release.TagName, "companion-")
		if semver.Compare(version, "v"+strings.TrimPrefix(req.CurrentVersion, "v")) <= 0 {
			continue
		}
		if newest != nil && semver.Compare(version, "v"+newest.Version) <= 0 {
			continue
		}
		assets := make([]github.ReleaseAsset, len(release.Assets))
		for i, asset := range release.Assets {
			assets[i] = github.ReleaseAsset{Name: asset.Name, Size: asset.Size, URL: asset.DownloadURL}
		}
		index := companionAssetMatcher(req, assets)
		if index < 0 {
			continue
		}
		asset := release.Assets[index]
		newest = &updater.Release{
			Version: strings.TrimPrefix(version, "v"), Channel: "stable",
			Name: release.Name, Notes: release.Body, PublishedAt: release.PublishedAt,
			Artifact: updater.Artifact{Filename: asset.Name, Size: asset.Size, Platform: req.Platform, Arch: req.Arch},
			Metadata: map[string]any{"github.asset.url": asset.DownloadURL, "github.release.tag": release.TagName},
		}
	}
	return newest, nil
}

// setupAutoUpdater configures the framework updater against the GitHub
// releases of this repository. The updater only checks for and announces
// releases (headless, WindowNone); the frontend renders its own popup and
// hands the user to the platform's normal install path — a browser download
// on desktop, the system APK installer on Android.
func setupAutoUpdater(app *application.App, service *ServerService) {
	if !updaterSupported() {
		return
	}
	provider, err := github.New(github.Config{
		Repository:   releaseRepository,
		AssetMatcher: companionAssetMatcher,
	})
	if err != nil {
		return
	}
	releaseProvider := &companionReleaseProvider{
		Provider: provider, client: &http.Client{Timeout: 30 * time.Second}, endpoint: releaseAPIURL,
	}
	if err := app.Updater.Init(updater.Config{
		CurrentVersion: appVersion,
		Providers:      []updater.Provider{releaseProvider},
		Window:         updater.WindowNone,
	}); err != nil {
		return
	}
	service.setUpdater(app)
	// Remember the pending release so DismissUpdate can record a skip for
	// exactly the version the user was offered.
	app.Event.On(updater.EventUpdateAvailable, func(event *application.CustomEvent) {
		if release, ok := event.Data.(*updater.Release); ok {
			service.notePendingRelease(release)
		}
	})
	// The check itself runs once on startup: the frontend calls
	// ServerService.CheckForUpdates after it has registered its event
	// listeners, so the "update available" popup can react to the result.
}
