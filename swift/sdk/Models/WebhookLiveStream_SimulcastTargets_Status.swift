import Foundation

public enum WebhookLiveStream_SimulcastTargets_Status: String, Codable {
    case idle = "idle"
    case starting = "starting"
    case broadcasting = "broadcasting"
    case errored = "errored"
}
