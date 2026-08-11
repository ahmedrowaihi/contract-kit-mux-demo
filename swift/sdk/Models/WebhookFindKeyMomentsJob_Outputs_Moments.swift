import Foundation

public struct WebhookFindKeyMomentsJob_Outputs_Moments: Codable {
    public let startMs: Double
    public let endMs: Double
    public let cues: [WebhookFindKeyMomentsJob_Outputs_Moments_Cues]
    public let overallScore: Double
    public let title: String
    public let quotableSegment: WebhookFindKeyMomentsJob_Outputs_Moments_QuotableSegment?
    public let audibleNarrative: String
    public let notableAudibleConcepts: [String]
    public let visualNarrative: String?
    public let notableVisualConcepts: [WebhookFindKeyMomentsJob_Outputs_Moments_NotableVisualConcepts]?

    public init(
        startMs: Double,
        endMs: Double,
        cues: [WebhookFindKeyMomentsJob_Outputs_Moments_Cues],
        overallScore: Double,
        title: String,
        quotableSegment: WebhookFindKeyMomentsJob_Outputs_Moments_QuotableSegment? = nil,
        audibleNarrative: String,
        notableAudibleConcepts: [String],
        visualNarrative: String? = nil,
        notableVisualConcepts: [WebhookFindKeyMomentsJob_Outputs_Moments_NotableVisualConcepts]? = nil
    ) {
        self.startMs = startMs
        self.endMs = endMs
        self.cues = cues
        self.overallScore = overallScore
        self.title = title
        self.quotableSegment = quotableSegment
        self.audibleNarrative = audibleNarrative
        self.notableAudibleConcepts = notableAudibleConcepts
        self.visualNarrative = visualNarrative
        self.notableVisualConcepts = notableVisualConcepts
    }

    enum CodingKeys: String, CodingKey {
        case startMs = "start_ms"
        case endMs = "end_ms"
        case cues
        case overallScore = "overall_score"
        case title
        case quotableSegment = "quotable_segment"
        case audibleNarrative = "audible_narrative"
        case notableAudibleConcepts = "notable_audible_concepts"
        case visualNarrative = "visual_narrative"
        case notableVisualConcepts = "notable_visual_concepts"
    }
}
