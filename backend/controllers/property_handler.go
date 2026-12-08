package controllers

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	propertyv1 "project_real_state/contracts/gen/property/v1"
	models "project_real_state/models/property"
	"project_real_state/repository"
	"project_real_state/validators"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

var (
	ErrPropertyNotFound = errors.New("property not found")
	ErrForbidden        = errors.New("you don't have permission to modify or delete this property")
	ErrAgentOnly        = errors.New("only agents can publish, edit, or delete properties")
)

// requireAgentID extracts the verified agent ID from context, rejecting unauthenticated
// callers with Unauthenticated and non-agent users with PermissionDenied.
func requireAgentID(ctx context.Context) (uint, error) {
	if agentID, ok := ctx.Value("agentID").(uint); ok && agentID > 0 {
		return agentID, nil
	}
	if userID, ok := ctx.Value("userID").(uint); ok && userID > 0 {
		return 0, status.Error(codes.PermissionDenied, ErrAgentOnly.Error())
	}
	return 0, status.Error(codes.Unauthenticated, "not authorized")
}

// PropertyHandler exposes PropertyService gRPC methods backed by a PropertyRepository.
type PropertyHandler struct {
	propertyv1.UnimplementedPropertyServiceServer
	repo repository.PropertyRepository
}

// NewPropertyHandler constructs a PropertyHandler with the given repository.
func NewPropertyHandler(repo repository.PropertyRepository) *PropertyHandler {
	return &PropertyHandler{
		repo: repo,
	}
}

// AddProperty validates and stores a new property owned by the authenticated agent.
func (h *PropertyHandler) AddProperty(
	ctx context.Context,
	req *propertyv1.AddPropertyRequest,
) (*propertyv1.AddPropertyResponse, error) {
	if req == nil || req.GetProperty() == nil {
		return nil, status.Error(codes.InvalidArgument, "property data is required")
	}

	agentID, err := requireAgentID(ctx)
	if err != nil {
		return nil, err
	}

	prop := fromProtoProperty(req.GetProperty(), agentID)

	// Validate property payload before saving to the database.
	if err := validators.ValidateProperty(prop); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	newID, err := h.repo.Add(ctx, prop)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error creating property: %v", err)
	}

	prop.ID = newID
	for i := range prop.PropertyImages {
		prop.PropertyImages[i].PropertyID = newID
	}

	return &propertyv1.AddPropertyResponse{
		Property: toProtoProperty(&prop),
	}, nil
}

// GetProperty fetches a single property by ID.
func (h *PropertyHandler) GetProperty(
	ctx context.Context,
	req *propertyv1.GetPropertyRequest,
) (*propertyv1.GetPropertyResponse, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "property id is required")
	}

	prop, err := h.repo.GetByID(ctx, uint(req.GetId()))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error querying property: %v", err)
	}
	if prop == nil {
		return nil, status.Error(codes.NotFound, ErrPropertyNotFound.Error())
	}

	return &propertyv1.GetPropertyResponse{
		Property: toProtoProperty(prop),
	}, nil
}

// UpdateProperty updates an existing property after checking agent ownership.
func (h *PropertyHandler) UpdateProperty(
	ctx context.Context,
	req *propertyv1.UpdatePropertyRequest,
) (*propertyv1.UpdatePropertyResponse, error) {
	if req == nil || req.GetProperty() == nil || req.GetProperty().GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "property and valid id are required")
	}

	requesterAgentID, err := requireAgentID(ctx)
	if err != nil {
		return nil, err
	}

	pbProp := req.GetProperty()
	propertyID := uint(pbProp.GetId())

	existing, err := h.repo.GetByID(ctx, propertyID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error querying property: %v", err)
	}
	if existing == nil {
		return nil, status.Error(codes.NotFound, ErrPropertyNotFound.Error())
	}
	if existing.AgentID != requesterAgentID {
		return nil, status.Error(codes.PermissionDenied, ErrForbidden.Error())
	}

	updated := fromProtoProperty(pbProp, existing.AgentID)
	updated.ID = propertyID

	// Validate updated property fields before persisting changes.
	if err := validators.ValidateProperty(updated); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.repo.Update(ctx, updated); err != nil {
		return nil, status.Errorf(codes.Internal, "error updating property: %v", err)
	}

	return &propertyv1.UpdatePropertyResponse{
		Property: toProtoProperty(&updated),
	}, nil
}

// DeleteProperty removes a property after verifying agent ownership.
func (h *PropertyHandler) DeleteProperty(
	ctx context.Context,
	req *propertyv1.GetPropertyRequest,
) (*wrapperspb.BoolValue, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "property id is required")
	}

	requesterAgentID, err := requireAgentID(ctx)
	if err != nil {
		return nil, err
	}

	propertyID := uint(req.GetId())

	prop, err := h.repo.GetByID(ctx, propertyID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error querying property: %v", err)
	}
	if prop == nil {
		return nil, status.Error(codes.NotFound, ErrPropertyNotFound.Error())
	}
	if prop.AgentID != requesterAgentID {
		return nil, status.Error(codes.PermissionDenied, ErrForbidden.Error())
	}

	if err := h.repo.Delete(ctx, propertyID); err != nil {
		return nil, status.Errorf(codes.Internal, "%s", fmt.Errorf("delete property %d: %w", propertyID, err))
	}

	return wrapperspb.Bool(true), nil
}

// fromProtoProperty maps an incoming Protobuf Property message to the domain model.
func fromProtoProperty(pbProp *propertyv1.Property, agentID uint) models.Property {
	images := make([]models.PropertyImage, 0, len(pbProp.GetPropertyImage()))
	for _, img := range pbProp.GetPropertyImage() {
		images = append(images, models.PropertyImage{
			ImageID:      strings.TrimSpace(img.GetImageID()),
			PropertyID:   uint(img.GetPropertyID()),
			Url:          strings.TrimSpace(img.GetUrl()),
			IsCover:      img.GetIsCover(),
			DisplayOrder: int(img.GetDisplayOrder()),
		})
	}

	prop := models.Property{
		ID:             uint(pbProp.GetId()),
		AgentID:        agentID,
		Name:           strings.TrimSpace(pbProp.GetName()),
		Description:    strings.TrimSpace(pbProp.GetDescription()),
		PropertyImages: images,
		Address:        strings.TrimSpace(pbProp.GetAddress()),
		Zone:           strings.TrimSpace(pbProp.GetZone()),
		PriceCents:     pbProp.GetPriceCents(),
		Currency:       strings.TrimSpace(pbProp.GetCurrency()),
		IsAvailable:    pbProp.GetIsAvailable(),
		SizeM2:         pbProp.GetSizeM2(),
		PropertyType:   "house",
	}

	// Extract polymorphic property details from the Protobuf oneof field.
	switch details := pbProp.GetDetails().(type) {
	case *propertyv1.Property_House:
		prop.PropertyType = "house"
		if details.House != nil {
			prop.Levels = details.House.GetLevels()
			prop.Bedrooms = details.House.GetBedrooms()
			prop.Bathrooms = details.House.GetBathrooms()
		}
	case *propertyv1.Property_Apartment:
		prop.PropertyType = "apartment"
		if details.Apartment != nil {
			prop.Floor = details.Apartment.GetFloor()
			prop.Rooms = details.Apartment.GetRooms()
		}
	case *propertyv1.Property_LandForSale:
		prop.PropertyType = "land"
		if details.LandForSale != nil {
			prop.QuantityOfParcels = details.LandForSale.GetQuantityOfParcels()
		}
	}

	return prop
}

// toProtoProperty converts a domain Property model into a Protobuf Property message.
func toProtoProperty(p *models.Property) *propertyv1.Property {
	pbImages := make([]*propertyv1.PropertyImage, 0, len(p.PropertyImages))
	for _, img := range p.PropertyImages {
		pbImages = append(pbImages, &propertyv1.PropertyImage{
			ImageID:      img.ImageID,
			PropertyID:   uint64(p.ID),
			Url:          img.Url,
			IsCover:      img.IsCover,
			DisplayOrder: int32(img.DisplayOrder),
		})
	}

	pbProp := &propertyv1.Property{
		Id:            uint64(p.ID),
		AgentID:       strconv.FormatUint(uint64(p.AgentID), 10),
		Name:          p.Name,
		Description:   p.Description,
		PropertyImage: pbImages,
		Address:       p.Address,
		Zone:          p.Zone,
		PriceCents:    p.PriceCents,
		Currency:      p.Currency,
		IsAvailable:   p.IsAvailable,
		SizeM2:        p.SizeM2,
	}

	// Populate the polymorphic oneof details according to PropertyType.
	switch p.PropertyType {
	case "apartment":
		pbProp.Details = &propertyv1.Property_Apartment{
			Apartment: &propertyv1.ApartmentDetails{
				Floor: p.Floor,
				Rooms: p.Rooms,
			},
		}
	case "land":
		pbProp.Details = &propertyv1.Property_LandForSale{
			LandForSale: &propertyv1.LandForSaleDetails{
				QuantityOfParcels: p.QuantityOfParcels,
			},
		}
	default:
		pbProp.Details = &propertyv1.Property_House{
			House: &propertyv1.HouseDetails{
				Levels:    p.Levels,
				Bedrooms:  p.Bedrooms,
				Bathrooms: p.Bathrooms,
			},
		}
	}

	return pbProp
}
