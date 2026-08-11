import Foundation

public struct DirectiveRunDetail: Codable {
    public let runId: String
    public let subjectId: String
    public let status: DirectiveRunDetail_Status
    public let nodeStates: [NodeState]
    public let startedAt: Int
    public let completedAt: Int?

    public init(
        runId: String,
        subjectId: String,
        status: DirectiveRunDetail_Status,
        nodeStates: [NodeState],
        startedAt: Int,
        completedAt: Int?
    ) {
        self.runId = runId
        self.subjectId = subjectId
        self.status = status
        self.nodeStates = nodeStates
        self.startedAt = startedAt
        self.completedAt = completedAt
    }

    enum CodingKeys: String, CodingKey {
        case runId = "run_id"
        case subjectId = "subject_id"
        case status
        case nodeStates = "node_states"
        case startedAt = "started_at"
        case completedAt = "completed_at"
    }
}
