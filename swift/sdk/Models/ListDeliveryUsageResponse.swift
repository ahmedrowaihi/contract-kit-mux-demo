import Foundation

public struct ListDeliveryUsageResponse: Codable {
    public let data: [DeliveryReport]
    public let timeframe: [Int64]
    public let limit: Int64
    public let page: Int32

    public init(
        data: [DeliveryReport],
        timeframe: [Int64],
        limit: Int64,
        page: Int32
    ) {
        self.data = data
        self.timeframe = timeframe
        self.limit = limit
        self.page = page
    }
}
