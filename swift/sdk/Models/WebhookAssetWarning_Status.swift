import Foundation

public enum WebhookAssetWarning_Status: String, Codable {
    case preparing = "preparing"
    case ready = "ready"
    case errored = "errored"
}
