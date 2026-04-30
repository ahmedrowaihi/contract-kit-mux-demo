import Foundation

public struct WebhookFindKeyMomentsJob_Outputs: Codable {
    public let moments: [WebhookFindKeyMomentsJob_Outputs_Moments]

    public init(
        moments: [WebhookFindKeyMomentsJob_Outputs_Moments]
    ) {
        self.moments = moments
    }
}
