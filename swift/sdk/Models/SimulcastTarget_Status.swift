import Foundation

public enum SimulcastTarget_Status: String, Codable {
    case idle = "idle"
    case starting = "starting"
    case broadcasting = "broadcasting"
    case errored = "errored"
}
