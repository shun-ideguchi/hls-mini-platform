package handler

import (
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type PlayerHandler struct {
	pageTemplate *template.Template
}

type playerPageData struct {
	VideoID     string
	PlaylistURL string
}

func NewPlayerHandler() (PlayerHandler, error) {
	pageTemplate, err := template.New("player").Parse(playerPageHTML)
	if err != nil {
		return PlayerHandler{}, err
	}

	return PlayerHandler{pageTemplate: pageTemplate}, nil
}

func (h PlayerHandler) Show(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	_ = h.pageTemplate.Execute(w, playerPageData{
		VideoID:     videoID,
		PlaylistURL: "/hls/" + videoID + "/master.m3u8",
	})
}

const playerPageHTML = `<!DOCTYPE html>
<html lang="ja">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>HLS Player</title>
    <style>
      :root {
        color-scheme: light;
        font-family: sans-serif;
      }

      body {
        margin: 0;
        padding: 24px;
        background: #f4f6f8;
        color: #17212b;
      }

      main {
        max-width: 960px;
        margin: 0 auto;
      }

      h1 {
        margin: 0 0 12px;
        font-size: 28px;
      }

      p {
        margin: 0 0 16px;
      }

      .panel {
        background: #ffffff;
        border: 1px solid #d7dee5;
        border-radius: 12px;
        padding: 16px;
      }

      video {
        width: 100%;
        background: #000;
        border-radius: 8px;
      }

      code {
        display: block;
        margin-top: 12px;
        padding: 12px;
        background: #f0f3f6;
        border-radius: 8px;
        overflow-wrap: anywhere;
      }

      #status {
        margin-top: 12px;
        color: #5b6773;
      }
    </style>
  </head>
  <body>
    <main>
      <h1>HLS Player</h1>
      <p>videoId: {{ .VideoID }}</p>

      <div class="panel">
        <video id="video" controls playsinline></video>
        <div id="status">loading...</div>
        <code>{{ .PlaylistURL }}</code>
      </div>
    </main>

    <script src="https://cdn.jsdelivr.net/npm/hls.js@1.6.13/dist/hls.min.js"></script>
    <script>
      const video = document.getElementById("video");
      const status = document.getElementById("status");
      const playlistUrl = "{{ .PlaylistURL }}";

      function setStatus(message) {
        status.textContent = message;
      }

      if (video.canPlayType("application/vnd.apple.mpegurl")) {
        video.src = playlistUrl;
        setStatus("native HLS playback");
      } else if (window.Hls && Hls.isSupported()) {
        const hls = new Hls();
        hls.loadSource(playlistUrl);
        hls.attachMedia(video);
        hls.on(Hls.Events.MANIFEST_PARSED, function () {
          setStatus("manifest loaded");
        });
        hls.on(Hls.Events.ERROR, function (_, data) {
          setStatus("playback error: " + data.details);
        });
      } else {
        setStatus("HLS is not supported in this browser");
      }
    </script>
  </body>
</html>
`
