import Foundation

public enum ListJobs_Param_Workflow: String, Codable {
    case summarize = "summarize"
    case moderate = "moderate"
    case generateChapters = "generate-chapters"
    case translateCaptions = "translate-captions"
    case askQuestions = "ask-questions"
    case findKeyMoments = "find-key-moments"
}
