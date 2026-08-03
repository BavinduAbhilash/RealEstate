package memory

import "sort"

func (s *Store) BuildManifestLocked(tour *Tour) Manifest {
	rooms := []*TourRoom{}
	for _, room := range s.TourRooms {
		if room.TourID == tour.ID {
			rooms = append(rooms, room)
		}
	}
	sort.Slice(rooms, func(i int, j int) bool { return rooms[i].SortOrder < rooms[j].SortOrder })
	nodes := []*TourNode{}
	for _, node := range s.TourNodes {
		if node.TourID == tour.ID {
			nodes = append(nodes, node)
		}
	}
	sort.Slice(nodes, func(i int, j int) bool { return nodes[i].SortOrder < nodes[j].SortOrder })
	edges := []*TourEdge{}
	for _, edge := range s.TourEdges {
		if edge.TourID == tour.ID {
			edges = append(edges, edge)
		}
	}
	hotspots := []*TourHotspot{}
	for _, hotspot := range s.TourHotspots {
		if hotspot.TourID == tour.ID {
			hotspots = append(hotspots, hotspot)
		}
	}
	assetURL := tour.PublicAssetBaseURL + "/assets/model.splat"
	for _, asset := range s.TourAssets {
		if asset.TourID == tour.ID && asset.AssetType == "gaussian_splat" && asset.PublicURL != "" {
			assetURL = asset.PublicURL
			break
		}
	}

	roomManifests := make([]ManifestRoom, 0, len(rooms))
	for _, room := range rooms {
		nodeIDs := []string{}
		for _, node := range nodes {
			if node.RoomID == room.ID {
				nodeIDs = append(nodeIDs, node.ID)
			}
		}
		roomManifests = append(roomManifests, ManifestRoom{ID: room.ID, Name: room.Name, Type: room.RoomType, NodeIDs: nodeIDs})
	}
	nodeManifests := make([]ManifestNode, 0, len(nodes))
	for _, node := range nodes {
		next := []string{}
		for _, edge := range edges {
			if edge.FromNodeID == node.ID {
				next = append(next, edge.ToNodeID)
			}
		}
		nodeManifests = append(nodeManifests, ManifestNode{
			ID:           node.ID,
			RoomID:       node.RoomID,
			Position:     []float64{node.PositionX, node.PositionY, node.PositionZ},
			Rotation:     []float64{node.RotationX, node.RotationY, node.RotationZ},
			Next:         next,
			ThumbnailURL: node.ThumbnailURL,
		})
	}
	hotspotManifests := make([]ManifestHotspot, 0, len(hotspots))
	for _, hotspot := range hotspots {
		hotspotManifests = append(hotspotManifests, ManifestHotspot{
			ID:          hotspot.ID,
			NodeID:      hotspot.NodeID,
			Label:       hotspot.Label,
			Description: hotspot.Description,
			Type:        hotspot.HotspotType,
			Position:    []float64{hotspot.PositionX, hotspot.PositionY, hotspot.PositionZ},
		})
	}
	return Manifest{
		TourID:      tour.ID,
		PropertyID:  tour.PropertyID,
		Version:     1,
		Asset:       ManifestAsset{Type: "gaussian_splat", Format: "splat", URL: assetURL},
		StartNodeID: tour.StartNodeID,
		Rooms:       roomManifests,
		Nodes:       nodeManifests,
		Hotspots:    hotspotManifests,
	}
}
