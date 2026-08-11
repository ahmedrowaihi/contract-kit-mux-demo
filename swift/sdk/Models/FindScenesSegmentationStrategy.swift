import Foundation

public enum FindScenesSegmentationStrategy: String, Codable {
    case editorialBeats = "editorial_beats"
    case topicChanges = "topic_changes"
    case visualTransitions = "visual_transitions"
    case actionProgression = "action_progression"
    case instructionalSteps = "instructional_steps"
}
