import Foundation

public struct FindScenesJobOutputs_Scenes_NotableVisualConcepts: Codable {
    public let concept: String
    public let score: Double
    public let rationale: String

    public init(
        concept: String,
        score: Double,
        rationale: String
    ) {
        self.concept = concept
        self.score = score
        self.rationale = rationale
    }
}
