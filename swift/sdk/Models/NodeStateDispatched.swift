import Foundation

public struct NodeStateDispatched: Codable {
    public let referenceId: String
    public let status: NodeStateDispatched_Status
    public let workflowName: NodeStateDispatched_WorkflowName
    public let jobId: String

    public init(
        referenceId: String,
        status: NodeStateDispatched_Status,
        workflowName: NodeStateDispatched_WorkflowName,
        jobId: String
    ) {
        self.referenceId = referenceId
        self.status = status
        self.workflowName = workflowName
        self.jobId = jobId
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case status
        case workflowName = "workflow_name"
        case jobId = "job_id"
    }
}
