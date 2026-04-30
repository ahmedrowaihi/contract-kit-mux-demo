import Foundation

public enum WebhookGenerateChaptersJob_Status: String, Codable {
    case pending = "pending"
    case processing = "processing"
    case completed = "completed"
    case errored = "errored"
    case cancelled = "cancelled"
}
