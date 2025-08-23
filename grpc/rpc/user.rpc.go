package rpc

import (
	"context"

	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (s *AAAMicroServer) CreateUser(ctx context.Context, in *aaa_pb.CreateUserInputPB) (*aaa_pb.UserPB, error) {
	userBS, err := s.UserService.CreateUser(ctx, &models.CreateUserInput{
		Username:  in.GetUsername(),
		FirstName: in.GetFirstName(),
		LastName:  in.GetLastName(),
		Email:     in.GetEmail(),
		Password:  in.GetPassword(),
	})

	if err != nil {
		return nil, err
	}

	userPB := &aaa_pb.UserPB{
		Id:        userBS.ID.Hex(),
		Username:  userBS.Username,
		FirstName: userBS.FirstName,
		LastName:  userBS.LastName,
		Email:     userBS.Email,
	}

	return userPB, nil
}

func (s *AAAMicroServer) GetUser(ctx context.Context, in *aaa_pb.GetUserInputPB) (*aaa_pb.UserPB, error) {
	userID, err := primitive.ObjectIDFromHex(in.Id)
	if err != nil {
		return nil, err
	}

	user, err := s.UserService.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	userPB := &aaa_pb.UserPB{
		Id:        user.ID.Hex(),
		Username:  user.Username,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
	}

	return userPB, nil
}

func (s *AAAMicroServer) UpdateUser(ctx context.Context, in *aaa_pb.UpdateUserInputPB) (*aaa_pb.UserPB, error) {
	userID, err := primitive.ObjectIDFromHex(in.GetId())
	if err != nil {
		return nil, err
	}

	user, err := s.UserService.UpdateUser(ctx, &models.UpdateUserInput{
		ID:        userID,
		Username:  in.GetUsername(),
		FirstName: in.GetFirstName(),
		LastName:  in.GetLastName(),
		Email:     in.GetEmail(),
		Password:  in.GetPassword(),
	})

	if err != nil {
		return nil, err
	}

	userPB := &aaa_pb.UserPB{
		Id:        user.ID.Hex(),
		Username:  user.Username,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
	}

	return userPB, nil
}
