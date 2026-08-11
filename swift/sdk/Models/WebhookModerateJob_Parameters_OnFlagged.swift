import Foundation

public struct WebhookModerateJob_Parameters_OnFlagged: Codable {
    public let action: WebhookModerateJob_Parameters_OnFlagged_Action

    public init(
        action: WebhookModerateJob_Parameters_OnFlagged_Action
    ) {
        self.action = action
    }
}
