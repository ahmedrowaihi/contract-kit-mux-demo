import Foundation

public enum WebhookAssetTrack_Status: String, Codable {
    case preparing = "preparing"
    case ready = "ready"
    case errored = "errored"
    case deleted = "deleted"
}
