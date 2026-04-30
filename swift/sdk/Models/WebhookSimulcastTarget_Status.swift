import Foundation

public enum WebhookSimulcastTarget_Status: String, Codable {
    case idle = "idle"
    case starting = "starting"
    case broadcasting = "broadcasting"
    case errored = "errored"
}
