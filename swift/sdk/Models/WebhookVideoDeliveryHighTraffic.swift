import Foundation

public struct WebhookVideoDeliveryHighTraffic: Codable {
    public let data: [WebhookVideoDeliveryHighTraffic_Data]?
    public let timeframe: [Int64]?
    public let threshold: Int64?
    public let id: String?

    public init(
        data: [WebhookVideoDeliveryHighTraffic_Data]? = nil,
        timeframe: [Int64]? = nil,
        threshold: Int64? = nil,
        id: String? = nil
    ) {
        self.data = data
        self.timeframe = timeframe
        self.threshold = threshold
        self.id = id
    }
}
