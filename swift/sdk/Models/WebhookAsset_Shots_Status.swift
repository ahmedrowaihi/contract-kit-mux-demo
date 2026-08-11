import Foundation

public enum WebhookAsset_Shots_Status: String, Codable {
    case pending = "pending"
    case completed = "completed"
    case errored = "errored"
    case skipped = "skipped"
    case deleted = "deleted"
}
