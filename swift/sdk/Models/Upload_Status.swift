import Foundation

public enum Upload_Status: String, Codable {
    case waiting = "waiting"
    case assetCreated = "asset_created"
    case errored = "errored"
    case cancelled = "cancelled"
    case timedOut = "timed_out"
}
