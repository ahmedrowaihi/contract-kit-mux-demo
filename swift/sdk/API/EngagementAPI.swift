import Foundation

public protocol EngagementAPI {
    /// GET /data/v1/engagement/assets/{ASSET_ID}/heatmap
    func getEngagementHeatmapAsset(
        ASSETID: String,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> GetEngagementHeatmapResponse

    /// GET /data/v1/engagement/assets/{ASSET_ID}/heatmap
    func getEngagementHeatmapAssetWithResponse(
        ASSETID: String,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> (GetEngagementHeatmapResponse, HTTPURLResponse)

    /// GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap
    func getEngagementHeatmapVideo(
        VIDEOID: String,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> GetEngagementHeatmapResponse

    /// GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap
    func getEngagementHeatmapVideoWithResponse(
        VIDEOID: String,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> (GetEngagementHeatmapResponse, HTTPURLResponse)

    /// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap
    func getEngagementHeatmapPlaybackId(
        PLAYBACKID: String,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> GetEngagementHeatmapResponse

    /// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap
    func getEngagementHeatmapPlaybackIdWithResponse(
        PLAYBACKID: String,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> (GetEngagementHeatmapResponse, HTTPURLResponse)

    /// GET /data/v1/engagement/assets/{ASSET_ID}/hotspots
    func getEngagementHotspotsAsset(
        ASSETID: String,
        timeframe]: [String]?,
        limit: Int32?,
        orderDirection: GetEngagementHotspotsAsset_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> GetEngagementHotspotsResponse

    /// GET /data/v1/engagement/assets/{ASSET_ID}/hotspots
    func getEngagementHotspotsAssetWithResponse(
        ASSETID: String,
        timeframe]: [String]?,
        limit: Int32?,
        orderDirection: GetEngagementHotspotsAsset_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> (GetEngagementHotspotsResponse, HTTPURLResponse)

    /// GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots
    func getEngagementHotspotsVideo(
        VIDEOID: String,
        timeframe]: [String]?,
        limit: Int32?,
        orderDirection: GetEngagementHotspotsVideo_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> GetEngagementHotspotsResponse

    /// GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots
    func getEngagementHotspotsVideoWithResponse(
        VIDEOID: String,
        timeframe]: [String]?,
        limit: Int32?,
        orderDirection: GetEngagementHotspotsVideo_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> (GetEngagementHotspotsResponse, HTTPURLResponse)

    /// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots
    func getEngagementHotspotsPlaybackId(
        PLAYBACKID: String,
        timeframe]: [String]?,
        limit: Int32?,
        orderDirection: GetEngagementHotspotsPlaybackId_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> GetEngagementHotspotsResponse

    /// GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots
    func getEngagementHotspotsPlaybackIdWithResponse(
        PLAYBACKID: String,
        timeframe]: [String]?,
        limit: Int32?,
        orderDirection: GetEngagementHotspotsPlaybackId_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> (GetEngagementHotspotsResponse, HTTPURLResponse)
}
