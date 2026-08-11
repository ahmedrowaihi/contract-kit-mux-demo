import Foundation

public enum NodeStateWaitingForSourceWorkflow_WorkflowName: String, Codable {
    case summarize = "summarize"
    case moderate = "moderate"
    case generateChapters = "generate-chapters"
    case findScenes = "find-scenes"
    case editCaptions = "edit-captions"
    case translateCaptions = "translate-captions"
    case translateAudio = "translate-audio"
    case askQuestions = "ask-questions"
    case findKeyMoments = "find-key-moments"
    case generateEngagementInsights = "generate-engagement-insights"
    case generatePremiumCaptions = "generate-premium-captions"
    case findBestThumbnails = "find-best-thumbnails"
}
