import Foundation

public struct ActionOnFlagged: Codable {
    public let action: ActionOnFlagged_Action

    public init(
        action: ActionOnFlagged_Action
    ) {
        self.action = action
    }
}
