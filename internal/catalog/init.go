package catalog

import (
	"github.com/iamyak/snackbox/internal/catalog/service"
	"github.com/iamyak/snackbox/internal/catalog/types"
)

func NewService() *service.Service {
	return service.NewService(seed())
}

func seed() []types.Item {
	return []types.Item{
		{ID: "suya-wrap", Name: "Suya Wrap", Description: "Spicy grilled beef in soft flatbread.", Price: 2500, Currency: "NGN", ImageURL: "https://placehold.co/400x300?text=Suya+Wrap"},
		{ID: "jollof-bowl", Name: "Jollof Rice Bowl", Description: "Smoky party jollof with grilled chicken.", Price: 3500, Currency: "NGN", ImageURL: "https://placehold.co/400x300?text=Jollof+Rice"},
		{ID: "puff-puff", Name: "Puff Puff (10 pcs)", Description: "Golden fried dough balls, lightly sweet.", Price: 1500, Currency: "NGN", ImageURL: "https://placehold.co/400x300?text=Puff+Puff"},
		{ID: "meat-pie", Name: "Meat Pie", Description: "Flaky pastry stuffed with seasoned beef.", Price: 1200, Currency: "NGN", ImageURL: "https://placehold.co/400x300?text=Meat+Pie"},
		{ID: "chapman", Name: "Chapman (bottle)", Description: "Classic Lagos cocktail mocktail.", Price: 2000, Currency: "NGN", ImageURL: "https://placehold.co/400x300?text=Chapman"},
		{ID: "plantain-chips", Name: "Plantain Chips", Description: "Crunchy salted plantain chips.", Price: 1000, Currency: "NGN", ImageURL: "https://placehold.co/400x300?text=Plantain+Chips"},
	}
}
