import Foundation

public enum WebhookAssetShots_Status: String, Codable {
    case pending = "pending"
    case completed = "completed"
    case errored = "errored"
    case skipped = "skipped"
    case deleted = "deleted"
}
