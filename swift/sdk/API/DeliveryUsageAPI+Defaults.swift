import Foundation

public extension DeliveryUsageAPI {
    /// GET /video/v1/delivery-usage
    func listDeliveryUsage(
        page: Int32? = nil,
        limit: Int32? = nil,
        assetId: String? = nil,
        liveStreamId: String? = nil,
        timeframe]: [String]? = nil
    ) async throws -> ListDeliveryUsageResponse {
        return try await self.listDeliveryUsage(page: page, limit: limit, assetId: assetId, liveStreamId: liveStreamId, timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /video/v1/delivery-usage
    func listDeliveryUsageWithResponse(
        page: Int32? = nil,
        limit: Int32? = nil,
        assetId: String? = nil,
        liveStreamId: String? = nil,
        timeframe]: [String]? = nil
    ) async throws -> (ListDeliveryUsageResponse, HTTPURLResponse) {
        return try await self.listDeliveryUsageWithResponse(page: page, limit: limit, assetId: assetId, liveStreamId: liveStreamId, timeframe]: timeframe], options: RequestOptions())
    }
}
