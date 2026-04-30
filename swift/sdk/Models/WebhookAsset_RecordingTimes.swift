import Foundation

public struct WebhookAsset_RecordingTimes: Codable {
    public let startedAt: WebhookAsset_RecordingTimes_StartedAt?
    public let duration: Double?
    public let type: WebhookAsset_RecordingTimes_Type?

    public init(
        startedAt: WebhookAsset_RecordingTimes_StartedAt? = nil,
        duration: Double? = nil,
        type: WebhookAsset_RecordingTimes_Type? = nil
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
