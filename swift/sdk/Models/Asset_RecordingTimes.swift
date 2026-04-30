import Foundation

public struct Asset_RecordingTimes: Codable {
    public let startedAt: Date?
    public let duration: Double?
    public let type: Asset_RecordingTimes_Type?

    public init(
        startedAt: Date? = nil,
        duration: Double? = nil,
        type: Asset_RecordingTimes_Type? = nil
    ) {
        self.startedAt = startedAt
        self.duration = duration
        self.type = type
    }

    enum CodingKeys: String, CodingKey {
        case startedAt = "started_at"
        case duration
        case type
    }
}
