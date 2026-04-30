import Foundation

public enum WebhookAsset_Tracks_Status: String, Codable {
    case preparing = "preparing"
    case ready = "ready"
    case errored = "errored"
    case deleted = "deleted"
}
