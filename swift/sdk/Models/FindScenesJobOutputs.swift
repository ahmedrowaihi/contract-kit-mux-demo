import Foundation

public struct FindScenesJobOutputs: Codable {
    public let scenes: [FindScenesJobOutputs_Scenes]

    public init(
        scenes: [FindScenesJobOutputs_Scenes]
    ) {
        self.scenes = scenes
    }
}
