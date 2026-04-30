import Foundation

public struct WebhookAsset_Progress: Codable {
    public let state: WebhookAsset_Progress_State
    public let progress: Double

    public init(
        state: WebhookAsset_Progress_State,
        progress: Double
    ) {
        self.state = state
        self.progress = progress
    }
}
