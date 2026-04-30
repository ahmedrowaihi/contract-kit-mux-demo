import Foundation

public struct InputFile: Codable {
    public let containerFormat: String?
    public let tracks: [InputTrack]?

    public init(
        containerFormat: String? = nil,
        tracks: [InputTrack]? = nil
    ) {
        self.containerFormat = containerFormat
        self.tracks = tracks
    }

    enum CodingKeys: String, CodingKey {
        case containerFormat = "container_format"
        case tracks
    }
}
