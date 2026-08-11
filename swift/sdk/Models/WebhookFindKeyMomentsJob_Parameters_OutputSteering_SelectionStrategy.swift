import Foundation

public enum WebhookFindKeyMomentsJob_Parameters_OutputSteering_SelectionStrategy: String, Codable {
    case standaloneHooks = "standalone_hooks"
    case educationalTakeaways = "educational_takeaways"
    case storyBeats = "story_beats"
    case productMoments = "product_moments"
    case speakerHighlights = "speaker_highlights"
}
