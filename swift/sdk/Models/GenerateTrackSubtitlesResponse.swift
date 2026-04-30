import Foundation

public struct GenerateTrackSubtitlesResponse: Codable {
    public let data: [Track]

    public init(
        data: [Track]
    ) {
        self.data = data
    }
}
