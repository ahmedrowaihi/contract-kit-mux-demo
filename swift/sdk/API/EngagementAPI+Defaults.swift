import Foundation

public extension EngagementAPI {
    /// GET /data/v1/engagement/assets/{ASSET_ID}/heatmap
    func getEngagementHeatmapAsset(
        ASSETID: String,
        timeframe]: [String]? = nil
    ) async throws -> GetEngagementHeatmapResponse {
        return try await self.getEngagementHeatmapAsset(ASSETID: ASSETID, timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/engagement/assets/{ASSET_ID}/heatmap
    func getEngagementHeatmapAssetWithResponse(
        ASSETID: String,
        timeframe]: [String]? = nil
    ) async throws -> (GetEngagementHeatmapResponse, HTTPURLResponse) {
        return try await self.getEngagementHeatmapAssetWithResponse(ASSETID: ASSETID, timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap
    func getEngagementHeatmapVideo(
        VIDEOID: String,
        timeframe]: [String]? = nil
    ) async throws -> GetEngagementHeatmapResponse {
        return try await self.getEngagementHeatmapVideo(VIDEOID: VIDEOID, timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap
    func getEngagementHeatmapVideoWithResponse(
        VIDEOID: String,
        timeframe]: [String]? = nil
    ) async throws -> (GetEngagementHeatmapResponse, HTTPURLResponse) {
        return try await self.getEngagementHeatmapVideoWithResponse(VIDEOID: VIDEOID, timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap
    func getEngagementHeatmapPlaybackId(
        PLAYBACKID: String,
        timeframe]: [String]? = nil
    ) async throws -> GetEngagementHeatmapResponse {
        return try await self.getEngagementHeatmapPlaybackId(PLAYBACKID: PLAYBACKID, timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap
    func getEngagementHeatmapPlaybackIdWithResponse(
        PLAYBACKID: String,
        timeframe]: [String]? = nil
    ) async throws -> (GetEngagementHeatmapResponse, HTTPURLResponse) {
        return try await self.getEngagementHeatmapPlaybackIdWithResponse(PLAYBACKID: PLAYBACKID, timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/engagement/assets/{ASSET_ID}/hotspots
    func getEngagementHotspotsAsset(
        ASSETID: String,
        timeframe]: [String]? = nil,
        limit: Int32? = nil,
        orderDirection: GetEngagementHotspotsAsset_Param_OrderDirection? = nil
    ) async throws -> GetEngagementHotspotsResponse {
        return try await self.getEngagementHotspotsAsset(ASSETID: ASSETID, timeframe]: timeframe], limit: limit, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/engagement/assets/{ASSET_ID}/hotspots
    func getEngagementHotspotsAssetWithResponse(
        ASSETID: String,
        timeframe]: [String]? = nil,
        limit: Int32? = nil,
        orderDirection: GetEngagementHotspotsAsset_Param_OrderDirection? = nil
    ) async throws -> (GetEngagementHotspotsResponse, HTTPURLResponse) {
        return try await self.getEngagementHotspotsAssetWithResponse(ASSETID: ASSETID, timeframe]: timeframe], limit: limit, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots
    func getEngagementHotspotsVideo(
        VIDEOID: String,
        timeframe]: [String]? = nil,
        limit: Int32? = nil,
        orderDirection: GetEngagementHotspotsVideo_Param_OrderDirection? = nil
    ) async throws -> GetEngagementHotspotsResponse {
        return try await self.getEngagementHotspotsVideo(VIDEOID: VIDEOID, timeframe]: timeframe], limit: limit, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots
    func getEngagementHotspotsVideoWithResponse(
        VIDEOID: String,
        timeframe]: [String]? = nil,
        limit: Int32? = nil,
        orderDirection: GetEngagementHotspotsVideo_Param_OrderDirection? = nil
    ) async throws -> (GetEngagementHotspotsResponse, HTTPURLResponse) {
        return try await self.getEngagementHotspotsVideoWithResponse(VIDEOID: VIDEOID, timeframe]: timeframe], limit: limit, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots
    func getEngagementHotspotsPlaybackId(
        PLAYBACKID: String,
        timeframe]: [String]? = nil,
        limit: Int32? = nil,
        orderDirection: GetEngagementHotspotsPlaybackId_Param_OrderDirection? = nil
    ) async throws -> GetEngagementHotspotsResponse {
        return try await self.getEngagementHotspotsPlaybackId(PLAYBACKID: PLAYBACKID, timeframe]: timeframe], limit: limit, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots
    func getEngagementHotspotsPlaybackIdWithResponse(
        PLAYBACKID: String,
        timeframe]: [String]? = nil,
        limit: Int32? = nil,
        orderDirection: GetEngagementHotspotsPlaybackId_Param_OrderDirection? = nil
    ) async throws -> (GetEngagementHotspotsResponse, HTTPURLResponse) {
        return try await self.getEngagementHotspotsPlaybackIdWithResponse(PLAYBACKID: PLAYBACKID, timeframe]: timeframe], limit: limit, orderDirection: orderDirection, options: RequestOptions())
    }
}
