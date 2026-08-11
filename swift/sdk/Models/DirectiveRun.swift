import Foundation

public struct DirectiveRun: Codable {
    public let runId: String
    public let subjectId: String
    public let status: DirectiveRun_Status

    public init(
        runId: String,
        subjectId: String,
        status: DirectiveRun_Status
    ) {
        self.runId = runId
        self.subjectId = subjectId
        self.status = status
    }

    enum CodingKeys: String, CodingKey {
        case runId = "run_id"
        case subjectId = "subject_id"
        case status
    }
}
