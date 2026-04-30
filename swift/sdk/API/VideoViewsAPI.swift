import Foundation

public protocol VideoViewsAPI {
    /// GET /data/v1/video-views
    func listVideoViews(
        limit: Int32?,
        page: Int32?,
        viewerId: String?,
        errorId: Int32?,
        orderDirection: ListVideoViews_Param_OrderDirection?,
        filters]: [String]?,
        metricFilters]: [String]?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> ListVideoViewsResponse

    /// GET /data/v1/video-views
    func listVideoViewsWithResponse(
        limit: Int32?,
        page: Int32?,
        viewerId: String?,
        errorId: Int32?,
        orderDirection: ListVideoViews_Param_OrderDirection?,
        filters]: [String]?,
        metricFilters]: [String]?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> (ListVideoViewsResponse, HTTPURLResponse)

    /// GET /data/v1/video-views/{VIDEO_VIEW_ID}
    func getVideoView(
        VIDEOVIEWID: String,
        options: RequestOptions
    ) async throws -> VideoViewResponse

    /// GET /data/v1/video-views/{VIDEO_VIEW_ID}
    func getVideoViewWithResponse(
        VIDEOVIEWID: String,
        options: RequestOptions
    ) async throws -> (VideoViewResponse, HTTPURLResponse)
}
