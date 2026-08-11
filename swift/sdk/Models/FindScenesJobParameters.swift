import Foundation

public struct FindScenesJobParameters: Codable {
    public let assetId: String
    public let languageCode: String?
    public let minScenes: Int?
    public let minSceneDurationMs: Int?
    public let outputSteering: FindScenesOutputSteering?

    public init(
        assetId: String,
        languageCode: String? = nil,
        minScenes: Int? = nil,
        minSceneDurationMs: Int? = nil,
        outputSteering: FindScenesOutputSteering? = nil
    ) {
        self.assetId = assetId
        self.languageCode = languageCode
        self.minScenes = minScenes
        self.minSceneDurationMs = minSceneDurationMs
        self.outputSteering = outputSteering
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case languageCode = "language_code"
        case minScenes = "min_scenes"
        case minSceneDurationMs = "min_scene_duration_ms"
        case outputSteering = "output_steering"
    }
}
