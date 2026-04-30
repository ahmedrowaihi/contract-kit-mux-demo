import Foundation

public struct MonitoringTimeseriesDatapoint: Codable {
    public let value: Double
    public let date: String
    public let concurrentViewers: Int64

    public init(
        value: Double,
        date: String,
        concurrentViewers: Int64
    ) {
        self.value = value
        self.date = date
        self.concurrentViewers = concurrentViewers
    }

    enum CodingKeys: String, CodingKey {
        case value
        case date
        case concurrentViewers = "concurrent_viewers"
    }
}
