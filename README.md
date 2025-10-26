# Projet TikTok - Pipeline CLI

Ce depot fournit une ossature Go pour construire un bot TikTok centre sur trois objectifs :

1. **Identifier les categories qui generent le plus de vues** grace a un module `insights`.
2. **Automatiser la collecte et le traitement video** (yt-dlp + FFmpeg).
3. **Imposer une validation humaine avant publication** via des commandes `review`.

## Structure

```
cmd/tiktokbot          # CLI Cobra (collect/process/publish/run/review/insights)
internal/collector     # Telechargement des sources
internal/processor     # Pipelines FFmpeg (stubs)
internal/publisher     # Publication TikTok + audit
internal/review        # Validation manuelle
internal/insights      # Classement des categories
internal/scheduler     # Abstraction de file de jobs
internal/store         # Modeles + interfaces de persistance
internal/config        # Chargement configuration (Viper)
internal/logging       # Logger zerolog partage
scripts/ffmpeg_test.sh # Verifications rapides FFmpeg/yt-dlp
```

## Utilisation

```
go run ./cmd/tiktokbot --postgres-url "postgres://..." run --category diy
go run ./cmd/tiktokbot review list
go run ./cmd/tiktokbot review approve vid_1 --notes "ok pour publier"
go run ./cmd/tiktokbot publish --video-id vid_1
go run ./cmd/tiktokbot insights --limit 5
```

Les sous-commandes fonctionnent actuellement avec un stockage en memoire (`memoryRepo`). Pour brancher une base reelle il suffira d'implementer les interfaces `store.VideoRepository`, `store.ReviewRepository` et `store.ObjectStore`.

### Etapes suivantes recommandees

- Greffer Postgres + Redis (ex: `sqlc` + `asynq`).
- Remplacer le stub `collector.Downloader` par des appels reels a yt-dlp.
- Implementer `processor.FFmpegPipeline` avec vos profils verticaux + sous-titres.
- Ajouter un module d'automatisation TikTok (API officielle ou navigateur headless).
- Etendre `insights.Service` pour agreger les metriques et ajuster dynamiquement les categories a collecter.
