import Foundation

public struct FindScenesBindingParameters: Codable {
    public let languageCode: String?
    public let minScenes: Int?
    public let minSceneDurationMs: Int?
    public let outputSteering: FindScenesOutputSteering?

    public init(
        languageCode: String? = nil,
        minScenes: Int? = nil,
        minSceneDurationMs: Int? = nil,
        outputSteering: FindScenesOutputSteering? = nil
    ) {
        self.languageCode = languageCode
        self.minScenes = minScenes
        self.minSceneDurationMs = minSceneDurationMs
        self.outputSteering = outputSteering
    }

    enum CodingKeys: String, CodingKey {
        case languageCode = "language_code"
        case minScenes = "min_scenes"
        case minSceneDurationMs = "min_scene_duration_ms"
        case outputSteering = "output_steering"
    }
}
