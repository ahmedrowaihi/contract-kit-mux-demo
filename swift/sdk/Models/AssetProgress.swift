import Foundation

public struct AssetProgress: Codable {
    public let state: AssetProgress_State
    public let progress: Double

    public init(
        state: AssetProgress_State,
        progress: Double
    ) {
        self.state = state
        self.progress = progress
    }
}
