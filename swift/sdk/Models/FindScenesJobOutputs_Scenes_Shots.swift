import Foundation

public struct FindScenesJobOutputs_Scenes_Shots: Codable {
    public let startMs: Double
    public let endMs: Double
    public let visualDescription: String

    public init(
        startMs: Double,
        endMs: Double,
        visualDescription: String
    ) {
        self.startMs = startMs
        self.endMs = endMs
        self.visualDescription = visualDescription
    }

    enum CodingKeys: String, CodingKey {
        case startMs = "start_ms"
        case endMs = "end_ms"
        case visualDescription = "visual_description"
    }
}
