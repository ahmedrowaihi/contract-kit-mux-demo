import Foundation

public struct CreateTrackResponse: Codable {
    public let data: Track

    public init(
        data: Track
    ) {
        self.data = data
    }
}
