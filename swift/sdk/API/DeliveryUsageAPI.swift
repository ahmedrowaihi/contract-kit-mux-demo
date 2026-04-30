import Foundation

public protocol DeliveryUsageAPI {
    /// GET /video/v1/delivery-usage
    func listDeliveryUsage(
        page: Int32?,
        limit: Int32?,
        assetId: String?,
        liveStreamId: String?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> ListDeliveryUsageResponse

    /// GET /video/v1/delivery-usage
    func listDeliveryUsageWithResponse(
        page: Int32?,
        limit: Int32?,
        assetId: String?,
        liveStreamId: String?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> (ListDeliveryUsageResponse, HTTPURLResponse)
}
