import Foundation

public protocol ModerateAPI {
    /// POST /robots/v0/jobs/moderate
    func createModerateJob(
        body: CreateModerateJobRequest,
        options: RequestOptions
    ) async throws -> ModerateJobResponse

    /// POST /robots/v0/jobs/moderate
    func createModerateJobWithResponse(
        body: CreateModerateJobRequest,
        options: RequestOptions
    ) async throws -> (ModerateJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/moderate/{JOB_ID}
    func getModerateJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> ModerateJobResponse

    /// GET /robots/v0/jobs/moderate/{JOB_ID}
    func getModerateJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (ModerateJobResponse, HTTPURLResponse)
}
