import Foundation

public enum WebhookTranslateCaptionsJob_Status: String, Codable {
    case pending = "pending"
    case processing = "processing"
    case completed = "completed"
    case errored = "errored"
    case cancelled = "cancelled"
}
