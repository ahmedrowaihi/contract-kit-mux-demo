import Foundation

public struct IncidentNotification: Codable {
    public let queuedAt: String
    public let id: Int64
    public let attemptedAt: String

    public init(
        queuedAt: String,
        id: Int64,
        attemptedAt: String
    ) {
        self.queuedAt = queuedAt
        self.id = id
        self.attemptedAt = attemptedAt
    }

    enum CodingKeys: String, CodingKey {
        case queuedAt = "queued_at"
        case id
        case attemptedAt = "attempted_at"
    }
}
