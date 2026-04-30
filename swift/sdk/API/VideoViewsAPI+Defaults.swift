import Foundation

public extension VideoViewsAPI {
    /// GET /data/v1/video-views
    func listVideoViews(
        limit: Int32? = nil,
        page: Int32? = nil,
        viewerId: String? = nil,
        errorId: Int32? = nil,
        orderDirection: ListVideoViews_Param_OrderDirection? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        timeframe]: [String]? = nil
    ) async throws -> ListVideoViewsResponse {
        return try await self.listVideoViews(limit: limit, page: page, viewerId: viewerId, errorId: errorId, orderDirection: orderDirection, filters]: filters], metricFilters]: metricFilters], timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/video-views
    func listVideoViewsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        viewerId: String? = nil,
        errorId: Int32? = nil,
        orderDirection: ListVideoViews_Param_OrderDirection? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        timeframe]: [String]? = nil
    ) async throws -> (ListVideoViewsResponse, HTTPURLResponse) {
        return try await self.listVideoViewsWithResponse(limit: limit, page: page, viewerId: viewerId, errorId: errorId, orderDirection: orderDirection, filters]: filters], metricFilters]: metricFilters], timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/video-views/{VIDEO_VIEW_ID}
    func getVideoView(
        VIDEOVIEWID: String
    ) async throws -> VideoViewResponse {
        return try await self.getVideoView(VIDEOVIEWID: VIDEOVIEWID, options: RequestOptions())
    }

    /// GET /data/v1/video-views/{VIDEO_VIEW_ID}
    func getVideoViewWithResponse(
        VIDEOVIEWID: String
    ) async throws -> (VideoViewResponse, HTTPURLResponse) {
        return try await self.getVideoViewWithResponse(VIDEOVIEWID: VIDEOVIEWID, options: RequestOptions())
    }
}
