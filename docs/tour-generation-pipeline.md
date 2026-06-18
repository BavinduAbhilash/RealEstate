# Tour Generation Pipeline

1. Owner creates listing.
2. Owner uploads a normal walkthrough video.
3. `media-service` records the asset and publishes `media.video_uploaded.v1`.
4. `tour-service` creates a tour job.
5. Video quality check runs.
6. If quality fails, tour job becomes `quality_failed`, Firestore `/tourStatus` updates, and owner gets retake instructions.
7. If quality passes, tour job becomes `payment_required`.
8. `payment-service` creates an AI tour payment order.
9. Owner pays with PayHere/WEBXPAY/mock provider.
10. `payment-service` verifies webhook and publishes `payment.succeeded.v1`.
11. `tour-service` marks tour job paid and publishes `tour.generation_requested.v1`.
12. `reconstruction-service` creates provider job and stores provider state.
13. Provider callback or polling reports completion.
14. `reconstruction-service` imports generated assets to Storage/GCS.
15. `reconstruction-service` publishes `reconstruction.completed.v1`.
16. `walking-point-service` creates walking nodes and edges.
17. `ai-metadata-service` creates room labels, translations, descriptions, summaries and hotspots.
18. `tour-service` creates `tour_manifest.json`.
19. `media-service` and `tour-service` ensure public assets are in the publishable path.
20. `tour-service` marks the tour `ready_for_review`.
21. Owner/admin previews and edits nodes/hotspots.
22. Listing/tour is published.

## Tour Manifest

```json
{
  "tour_id": "tour_123",
  "property_id": "property_123",
  "version": 1,
  "asset": {
    "type": "gaussian_splat",
    "format": "splat",
    "url": "https://cdn.example.com/public/tours/tour_123/assets/model.splat"
  },
  "start_node_id": "node_entrance",
  "rooms": [
    {
      "id": "room_living",
      "name": "Living Room",
      "type": "living_room",
      "node_ids": ["node_living_1", "node_living_2"]
    }
  ],
  "nodes": [
    {
      "id": "node_entrance",
      "room_id": "room_entrance",
      "position": [0, 1.6, 0],
      "rotation": [0, 90, 0],
      "next": ["node_living_1"],
      "thumbnail_url": "https://cdn.example.com/public/tours/tour_123/thumbs/node_entrance.jpg"
    }
  ],
  "hotspots": [
    {
      "id": "hotspot_1",
      "node_id": "node_living_1",
      "label": "Large front window",
      "type": "feature",
      "position": [1.2, 1.4, -2.1]
    }
  ]
}
```

