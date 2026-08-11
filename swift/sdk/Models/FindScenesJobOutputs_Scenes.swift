import Foundation

public struct FindScenesJobOutputs_Scenes: Codable {
    public let startMs: Double
    public let endMs: Double
    public let title: String
    public let cues: [FindScenesJobOutputs_Scenes_Cues]
    public let audibleNarrative: String?
    public let blendedNarrative: String?
    public let notableAudibleConcepts: [String]?
    public let visualNarrative: String?
    public let notableVisualConcepts: [FindScenesJobOutputs_Scenes_NotableVisualConcepts]?
    public let shots: [FindScenesJobOutputs_Scenes_Shots]?
    public let shotCount: Int

    public init(
        startMs: Double,
        endMs: Double,
        title: String,
        cues: [FindScenesJobOutputs_Scenes_Cues],
        audibleNarrative: String? = nil,
        blendedNarrative: String? = nil,
        notableAudibleConcepts: [String]? = nil,
        visualNarrative: String? = nil,
        notableVisualConcepts: [FindScenesJobOutputs_Scenes_NotableVisualConcepts]? = nil,
        shots: [FindScenesJobOutputs_Scenes_Shots]? = nil,
        shotCount: Int
    ) {
        self.startMs = startMs
        self.endMs = endMs
        self.title = title
        self.cues = cues
        self.audibleNarrative = audibleNarrative
        self.blendedNarrative = blendedNarrative
        self.notableAudibleConcepts = notableAudibleConcepts
        self.visualNarrative = visualNarrative
        self.notableVisualConcepts = notableVisualConcepts
        self.shots = shots
        self.shotCount = shotCount
    }

    enum CodingKeys: String, CodingKey {
        case startMs = "start_ms"
        case endMs = "end_ms"
        case title
        case cues
        case audibleNarrative = "audible_narrative"
        case blendedNarrative = "blended_narrative"
        case notableAudibleConcepts = "notable_audible_concepts"
        case visualNarrative = "visual_narrative"
        case notableVisualConcepts = "notable_visual_concepts"
        case shots
        case shotCount = "shot_count"
    }
}
