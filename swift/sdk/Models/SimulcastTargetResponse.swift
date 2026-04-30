import Foundation

public struct SimulcastTargetResponse: Codable {
    public let data: SimulcastTarget

    public init(
        data: SimulcastTarget
    ) {
        self.data = data
    }
}
