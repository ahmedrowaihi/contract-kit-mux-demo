import Foundation

public struct WebhookAsset_RecordingTimes_StartedAt: Codable {
    public let nanos: Int32?
    public let seconds: Int32

    public init(
        nanos: Int32? = nil,
        seconds: Int32
    ) {
        self.nanos = nanos
        self.seconds = seconds
    }
}
