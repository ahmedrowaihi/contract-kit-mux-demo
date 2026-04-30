import Foundation

public enum WebhookAsset_Master_Status: String, Codable {
    case ready = "ready"
    case preparing = "preparing"
    case errored = "errored"
}
